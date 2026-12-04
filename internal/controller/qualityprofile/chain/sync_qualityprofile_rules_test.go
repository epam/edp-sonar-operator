package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	ctrl "sigs.k8s.io/controller-runtime"

	sonarApi "github.com/epam/edp-sonar-operator/api/v1alpha1"
	"github.com/epam/edp-sonar-operator/pkg/client/sonar"
	"github.com/epam/edp-sonar-operator/pkg/client/sonar/mocks"
)

func TestSyncQualityProfileRules_ServeRequest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		profile        *sonarApi.SonarQualityProfile
		sonarApiClient func(t *testing.T) sonarApiClient
		wantErr        require.ErrorAssertionFunc
	}{
		{
			name: "rules are synced",
			profile: &sonarApi.SonarQualityProfile{
				Spec: sonarApi.SonarQualityProfileSpec{
					Name: "test-profile",
					Rules: map[string]sonarApi.Rule{
						"rule1": {
							Severity: "MAJOR",
							Params:   "key1=v1;key2=v2",
						},
						"rule2": {
							Severity: "CRITICAL",
							Params:   "key3=v3;key4=v4",
						},
					},
				},
			},
			sonarApiClient: func(t *testing.T) sonarApiClient {
				m := mocks.NewMockClientInterface(t)

				m.On("GetQualityProfile", mock.Anything, "test-profile", mock.Anything).
					Return(&sonar.QualityProfile{
						Key: "test-profile-key",
					}, nil)
				m.On("GetQualityProfileActiveRules", mock.Anything, "test-profile-key").
					Return([]sonar.Rule{
						{
							Key:      "rule1",
							Severity: "MAJOR",
							Params:   "key1=v1;key2=v2",
						},
						{
							Key:      "rule3",
							Severity: "MAJOR",
							Params:   "key5=v5;key6=v6",
						},
					}, nil)
				m.On("ActivateQualityProfileRule", mock.Anything, "test-profile-key", sonar.Rule{
					Rule:     "rule2",
					Severity: "CRITICAL",
					Params:   "key3=v3;key4=v4",
				}).
					Return(nil)
				m.On("DeactivateQualityProfileRule", mock.Anything, "test-profile-key", "rule3").
					Return(nil)

				return m
			},
			wantErr: require.NoError,
		},
		{
			name: "failed to deactivate rule",
			profile: &sonarApi.SonarQualityProfile{
				Spec: sonarApi.SonarQualityProfileSpec{
					Name:  "test-profile",
					Rules: map[string]sonarApi.Rule{},
				},
			},
			sonarApiClient: func(t *testing.T) sonarApiClient {
				m := mocks.NewMockClientInterface(t)

				m.On("GetQualityProfile", mock.Anything, "test-profile", mock.Anything).
					Return(&sonar.QualityProfile{
						Key: "test-profile-key",
					}, nil)
				m.On("GetQualityProfileActiveRules", mock.Anything, "test-profile-key").
					Return([]sonar.Rule{
						{
							Key:      "rule1",
							Severity: "MAJOR",
							Params:   "key1=v1;key2=v2",
						},
					}, nil)
				m.On("DeactivateQualityProfileRule", mock.Anything, "test-profile-key", "rule1").
					Return(errors.New("deactivate rule error"))

				return m
			},
			wantErr: func(t require.TestingT, err error, i ...interface{}) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "deactivate rule error")
			},
		},
		{
			name: "failed to activate rule",
			profile: &sonarApi.SonarQualityProfile{
				Spec: sonarApi.SonarQualityProfileSpec{
					Name: "test-profile",
					Rules: map[string]sonarApi.Rule{
						"rule1": {
							Severity: "MAJOR",
							Params:   "key1=v1;key2=v2",
						},
					},
				},
			},
			sonarApiClient: func(t *testing.T) sonarApiClient {
				m := mocks.NewMockClientInterface(t)

				m.On("GetQualityProfile", mock.Anything, "test-profile", mock.Anything).
					Return(&sonar.QualityProfile{
						Key: "test-profile-key",
					}, nil)
				m.On("GetQualityProfileActiveRules", mock.Anything, "test-profile-key").
					Return([]sonar.Rule{}, nil)
				m.On("ActivateQualityProfileRule", mock.Anything, "test-profile-key", sonar.Rule{
					Rule:     "rule1",
					Severity: "MAJOR",
					Params:   "key1=v1;key2=v2",
				}).
					Return(errors.New("activate rule error"))

				return m
			},
			wantErr: func(t require.TestingT, err error, i ...interface{}) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "activate rule error")
			},
		},
		{
			name: "failed to get active rules",
			profile: &sonarApi.SonarQualityProfile{
				Spec: sonarApi.SonarQualityProfileSpec{
					Name: "test-profile",
				},
			},
			sonarApiClient: func(t *testing.T) sonarApiClient {
				m := mocks.NewMockClientInterface(t)

				m.On("GetQualityProfile", mock.Anything, "test-profile", mock.Anything).
					Return(&sonar.QualityProfile{
						Key: "test-profile-key",
					}, nil)
				m.On("GetQualityProfileActiveRules", mock.Anything, "test-profile-key").
					Return(nil, errors.New("get active rules error"))

				return m
			},
			wantErr: func(t require.TestingT, err error, i ...interface{}) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "get active rules error")
			},
		},
		{
			name: "failed to get quality profile",
			profile: &sonarApi.SonarQualityProfile{
				Spec: sonarApi.SonarQualityProfileSpec{
					Name: "test-profile",
				},
			},
			sonarApiClient: func(t *testing.T) sonarApiClient {
				m := mocks.NewMockClientInterface(t)

				m.On("GetQualityProfile", mock.Anything, "test-profile", mock.Anything).
					Return(nil, errors.New("get quality profile error"))

				return m
			},
			wantErr: func(t require.TestingT, err error, i ...interface{}) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "get quality profile error")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := NewSyncQualityProfileRules(tt.sonarApiClient(t))
			err := h.ServeRequest(ctrl.LoggerInto(context.Background(), logr.Discard()), tt.profile)
			tt.wantErr(t, err)
		})
	}
}

func TestSyncQualityProfileRules_ServeRequest_InheritanceAndDrift(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		rules  map[string]sonarApi.Rule
		active []sonar.Rule
		setup  func(m *mocks.MockClientInterface)
	}{
		{
			name:  "inherited and overridden rules absent from spec are not deactivated",
			rules: map[string]sonarApi.Rule{},
			active: []sonar.Rule{
				{Key: "inherited", Severity: "MAJOR", Inherit: sonar.InheritInherited},
				{Key: "overridden", Severity: "MINOR", Inherit: sonar.InheritOverrides},
				{Key: "own", Severity: "MAJOR", Inherit: sonar.InheritNone},
				{Key: "legacy", Severity: "MAJOR"},
			},
			setup: func(m *mocks.MockClientInterface) {
				m.On("DeactivateQualityProfileRule", mock.Anything, "key", "own").Return(nil).Once()
				m.On("DeactivateQualityProfileRule", mock.Anything, "key", "legacy").Return(nil).Once()
			},
		},
		{
			name:  "severity drift re-activates the rule, case-insensitive match does not",
			rules: map[string]sonarApi.Rule{"drift": {Severity: "CRITICAL"}, "same": {Severity: "major"}},
			active: []sonar.Rule{
				{Key: "drift", Severity: "MAJOR", Inherit: sonar.InheritNone},
				{Key: "same", Severity: "MAJOR", Inherit: sonar.InheritNone},
			},
			setup: func(m *mocks.MockClientInterface) {
				m.On("ActivateQualityProfileRule", mock.Anything, "key",
					sonar.Rule{Rule: "drift", Severity: "CRITICAL"}).Return(nil).Once()
			},
		},
		{
			name:  "inherited rule with different severity is overridden",
			rules: map[string]sonarApi.Rule{"inh": {Severity: "MINOR"}},
			active: []sonar.Rule{
				{Key: "inh", Severity: "MAJOR", Inherit: sonar.InheritInherited},
			},
			setup: func(m *mocks.MockClientInterface) {
				m.On("ActivateQualityProfileRule", mock.Anything, "key",
					sonar.Rule{Rule: "inh", Severity: "MINOR"}).Return(nil).Once()
			},
		},
		{
			name:  "inherited rule with same severity needs no call",
			rules: map[string]sonarApi.Rule{"inh": {Severity: "MAJOR"}},
			active: []sonar.Rule{
				{Key: "inh", Severity: "MAJOR", Inherit: sonar.InheritInherited},
			},
			setup: func(*mocks.MockClientInterface) {},
		},
		{
			name:  "empty spec severity is not drift",
			rules: map[string]sonarApi.Rule{"r": {}},
			active: []sonar.Rule{
				{Key: "r", Severity: "BLOCKER", Inherit: sonar.InheritNone},
			},
			setup: func(*mocks.MockClientInterface) {},
		},
		{
			name:  "params drift re-activates the rule",
			rules: map[string]sonarApi.Rule{"r": {Severity: "MAJOR", Params: "a=2"}},
			active: []sonar.Rule{
				{Key: "r", Severity: "MAJOR", Params: "a=1", Inherit: sonar.InheritNone},
			},
			setup: func(m *mocks.MockClientInterface) {
				m.On("ActivateQualityProfileRule", mock.Anything, "key",
					sonar.Rule{Rule: "r", Severity: "MAJOR", Params: "a=2"}).Return(nil).Once()
			},
		},
		{
			name:  "quoted spec param equal to unquoted active param needs no call",
			rules: map[string]sonarApi.Rule{"r": {Severity: "MAJOR", Params: `max="3";format="^[A-Z]+$"`}},
			active: []sonar.Rule{
				{Key: "r", Severity: "MAJOR", Params: "max=3;format=^[A-Z]+$", Inherit: sonar.InheritNone},
			},
			setup: func(*mocks.MockClientInterface) {},
		},
		{
			name:  "quoted spec param different from active param re-activates the rule",
			rules: map[string]sonarApi.Rule{"r": {Severity: "MAJOR", Params: `max="4"`}},
			active: []sonar.Rule{
				{Key: "r", Severity: "MAJOR", Params: "max=3", Inherit: sonar.InheritNone},
			},
			setup: func(m *mocks.MockClientInterface) {
				m.On("ActivateQualityProfileRule", mock.Anything, "key",
					sonar.Rule{Rule: "r", Severity: "MAJOR", Params: `max="4"`}).Return(nil).Once()
			},
		},
		{
			name:  "value containing '=' compares correctly",
			rules: map[string]sonarApi.Rule{"r": {Severity: "MAJOR", Params: `expr="a=b";max=3`}},
			active: []sonar.Rule{
				{Key: "r", Severity: "MAJOR", Params: "expr=a=b;max=3", Inherit: sonar.InheritNone},
			},
			setup: func(*mocks.MockClientInterface) {},
		},
		{
			name:  "value containing '=' that differs re-activates the rule",
			rules: map[string]sonarApi.Rule{"r": {Severity: "MAJOR", Params: "expr=a=c"}},
			active: []sonar.Rule{
				{Key: "r", Severity: "MAJOR", Params: "expr=a=b", Inherit: sonar.InheritNone},
			},
			setup: func(m *mocks.MockClientInterface) {
				m.On("ActivateQualityProfileRule", mock.Anything, "key",
					sonar.Rule{Rule: "r", Severity: "MAJOR", Params: "expr=a=c"}).Return(nil).Once()
			},
		},
		{
			name:  "quoted ';' in a value does not split the param",
			rules: map[string]sonarApi.Rule{"r": {Severity: "MAJOR", Params: `sep=";";max="3"`}},
			active: []sonar.Rule{
				{Key: "r", Severity: "MAJOR", Params: `sep=";";max=3`, Inherit: sonar.InheritNone},
			},
			setup: func(*mocks.MockClientInterface) {},
		},
		{
			name:  "matching params need no call",
			rules: map[string]sonarApi.Rule{"r": {Severity: "MAJOR", Params: "b=2;a=1"}},
			active: []sonar.Rule{
				{Key: "r", Severity: "MAJOR", Params: "a=1;b=2", Inherit: sonar.InheritNone},
			},
			setup: func(*mocks.MockClientInterface) {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := mocks.NewMockClientInterface(t)
			m.On("GetQualityProfile", mock.Anything, "p", "java").Return(&sonar.QualityProfile{Key: "key"}, nil)
			m.On("GetQualityProfileActiveRules", mock.Anything, "key").Return(tt.active, nil)
			tt.setup(m)

			profile := &sonarApi.SonarQualityProfile{
				Spec: sonarApi.SonarQualityProfileSpec{Name: "p", Language: "java", Rules: tt.rules},
			}

			err := NewSyncQualityProfileRules(m).
				ServeRequest(ctrl.LoggerInto(context.Background(), logr.Discard()), profile)
			require.NoError(t, err)
		})
	}
}
