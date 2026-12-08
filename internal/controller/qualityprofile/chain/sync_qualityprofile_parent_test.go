package chain

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	ctrl "sigs.k8s.io/controller-runtime"

	sonarApi "github.com/epam/edp-sonar-operator/api/v1alpha1"
	"github.com/epam/edp-sonar-operator/pkg/client/sonar"
	"github.com/epam/edp-sonar-operator/pkg/client/sonar/mocks"
)

func TestSyncQualityProfileParent_ServeRequest(t *testing.T) {
	t.Parallel()

	newProfile := func(parent string) *sonarApi.SonarQualityProfile {
		return &sonarApi.SonarQualityProfile{
			Spec: sonarApi.SonarQualityProfileSpec{Name: "new-way", Language: "java", Parent: parent},
		}
	}

	tests := []struct {
		name    string
		profile *sonarApi.SonarQualityProfile
		setup   func(m *mocks.MockClientInterface)
		wantErr require.ErrorAssertionFunc
	}{
		{
			name:    "parent is not set",
			profile: newProfile(""),
			setup:   func(*mocks.MockClientInterface) {},
			wantErr: require.NoError,
		},
		{
			name:    "parent name matches",
			profile: newProfile("Sonar way"),
			setup: func(m *mocks.MockClientInterface) {
				m.On("GetQualityProfile", mock.Anything, "new-way", "java").
					Return(&sonar.QualityProfile{Key: "k", ParentName: "Sonar way"}, nil)
			},
			wantErr: require.NoError,
		},
		{
			name:    "no parent, change parent is called",
			profile: newProfile("Sonar way"),
			setup: func(m *mocks.MockClientInterface) {
				m.On("GetQualityProfile", mock.Anything, "new-way", "java").
					Return(&sonar.QualityProfile{Key: "k"}, nil)
				m.On("GetQualityProfile", mock.Anything, "Sonar way", "java").
					Return(&sonar.QualityProfile{Key: "p"}, nil)
				m.On("ChangeQualityProfileParent", mock.Anything, "new-way", "java", "Sonar way").
					Return(nil).Once()
			},
			wantErr: require.NoError,
		},
		{
			name:    "different parent, change parent is called",
			profile: newProfile("Sonar way"),
			setup: func(m *mocks.MockClientInterface) {
				m.On("GetQualityProfile", mock.Anything, "new-way", "java").
					Return(&sonar.QualityProfile{Key: "k", ParentKey: "other-key", ParentName: "Other"}, nil)
				m.On("GetQualityProfile", mock.Anything, "Sonar way", "java").
					Return(&sonar.QualityProfile{Key: "p"}, nil)
				m.On("ChangeQualityProfileParent", mock.Anything, "new-way", "java", "Sonar way").
					Return(nil).Once()
			},
			wantErr: require.NoError,
		},
		{
			name:    "change parent fails",
			profile: newProfile("Sonar way"),
			setup: func(m *mocks.MockClientInterface) {
				m.On("GetQualityProfile", mock.Anything, "new-way", "java").
					Return(&sonar.QualityProfile{Key: "k"}, nil)
				m.On("GetQualityProfile", mock.Anything, "Sonar way", "java").
					Return(&sonar.QualityProfile{Key: "p"}, nil)
				m.On("ChangeQualityProfileParent", mock.Anything, "new-way", "java", "Sonar way").
					Return(errors.New("change parent error"))
			},
			wantErr: func(t require.TestingT, err error, _ ...interface{}) {
				require.ErrorContains(t, err, "change parent error")
			},
		},
		{
			name:    "parent profile does not exist",
			profile: newProfile("Sonar way"),
			setup: func(m *mocks.MockClientInterface) {
				m.On("GetQualityProfile", mock.Anything, "new-way", "java").
					Return(&sonar.QualityProfile{Key: "k"}, nil)
				m.On("GetQualityProfile", mock.Anything, "Sonar way", "java").
					Return(nil, sonar.NewHTTPError(http.StatusNotFound, "not found"))
			},
			wantErr: func(t require.TestingT, err error, _ ...interface{}) {
				require.ErrorContains(t, err, `parent quality profile "Sonar way" not found`)
			},
		},
		{
			name:    "get parent profile fails",
			profile: newProfile("Sonar way"),
			setup: func(m *mocks.MockClientInterface) {
				m.On("GetQualityProfile", mock.Anything, "new-way", "java").
					Return(&sonar.QualityProfile{Key: "k"}, nil)
				m.On("GetQualityProfile", mock.Anything, "Sonar way", "java").
					Return(nil, errors.New("get parent error"))
			},
			wantErr: func(t require.TestingT, err error, _ ...interface{}) {
				require.ErrorContains(t, err, "get parent error")
			},
		},
		{
			name:    "get profile fails",
			profile: newProfile("Sonar way"),
			setup: func(m *mocks.MockClientInterface) {
				m.On("GetQualityProfile", mock.Anything, "new-way", "java").
					Return(nil, errors.New("get error"))
			},
			wantErr: func(t require.TestingT, err error, _ ...interface{}) {
				require.ErrorContains(t, err, "get error")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := mocks.NewMockClientInterface(t)
			tt.setup(m)

			err := NewSyncQualityProfileParent(m).
				ServeRequest(ctrl.LoggerInto(context.Background(), logr.Discard()), tt.profile)
			tt.wantErr(t, err)
		})
	}
}
