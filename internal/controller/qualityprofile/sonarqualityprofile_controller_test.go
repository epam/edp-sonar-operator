package qualityprofile

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/epam/edp-sonar-operator/api/common"
	sonarApi "github.com/epam/edp-sonar-operator/api/v1alpha1"
)

func TestSonarQualityProfileReconciler_mapToChildProfiles(t *testing.T) {
	t.Parallel()

	newProfile := func(ns, crName, name, language, parent, sonarName string) *sonarApi.SonarQualityProfile {
		return &sonarApi.SonarQualityProfile{
			ObjectMeta: metav1.ObjectMeta{Name: crName, Namespace: ns},
			Spec: sonarApi.SonarQualityProfileSpec{
				Name:     name,
				Language: language,
				Parent:   parent,
				SonarRef: common.SonarRef{Name: sonarName},
			},
		}
	}

	scheme := runtime.NewScheme()
	require.NoError(t, sonarApi.AddToScheme(scheme))

	parent := newProfile("ns", "parent", "Sonar way", "java", "", "sonar")

	tests := []struct {
		name     string
		profiles []*sonarApi.SonarQualityProfile
		want     []string
	}{
		{
			name: "only direct children of the same language, Sonar and namespace",
			profiles: []*sonarApi.SonarQualityProfile{
				newProfile("ns", "child", "new-way", "java", "Sonar way", "sonar"),
				newProfile("ns", "other-language", "new-way-go", "go", "Sonar way", "sonar"),
				newProfile("ns", "other-sonar", "new-way-2", "java", "Sonar way", "other"),
				newProfile("other-ns", "other-ns-child", "new-way", "java", "Sonar way", "sonar"),
				newProfile("ns", "no-parent", "plain", "java", "", "sonar"),
				newProfile("ns", "unrelated", "unrelated", "java", "something else", "sonar"),
			},
			want: []string{"child"},
		},
		{
			name: "all descendants over several levels",
			profiles: []*sonarApi.SonarQualityProfile{
				newProfile("ns", "b", "b", "java", "Sonar way", "sonar"),
				newProfile("ns", "c", "c", "java", "b", "sonar"),
				newProfile("ns", "d", "d", "java", "c", "sonar"),
				newProfile("ns", "b2", "b2", "java", "Sonar way", "sonar"),
				newProfile("ns", "c2", "c2", "java", "b2", "sonar"),
				newProfile("ns", "x", "x", "java", "y", "sonar"),
			},
			want: []string{"b", "b2", "c", "c2", "d"},
		},
		{
			name: "descendants of other language or Sonar are not followed",
			profiles: []*sonarApi.SonarQualityProfile{
				newProfile("ns", "b", "b", "java", "Sonar way", "sonar"),
				newProfile("ns", "c-go", "c", "go", "b", "sonar"),
				newProfile("ns", "c-other", "c-other", "java", "b", "other"),
				newProfile("ns", "d", "d", "go", "c", "sonar"),
			},
			want: []string{"b"},
		},
		{
			name: "cycle through the parent name terminates",
			profiles: []*sonarApi.SonarQualityProfile{
				newProfile("ns", "b", "b", "java", "Sonar way", "sonar"),
				newProfile("ns", "c", "c", "java", "b", "sonar"),
				newProfile("ns", "again", "Sonar way", "java", "c", "sonar"),
			},
			want: []string{"again", "b", "c"},
		},
		{
			name: "cycle among descendants terminates",
			profiles: []*sonarApi.SonarQualityProfile{
				newProfile("ns", "b", "b", "java", "Sonar way", "sonar"),
				newProfile("ns", "c", "c", "java", "b", "sonar"),
				newProfile("ns", "b-dup", "b", "java", "c", "sonar"),
			},
			want: []string{"b", "b-dup", "c"},
		},
		{
			name: "unreachable cycle is ignored",
			profiles: []*sonarApi.SonarQualityProfile{
				newProfile("ns", "x", "x", "java", "y", "sonar"),
				newProfile("ns", "y", "y", "java", "x", "sonar"),
			},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			builder := fake.NewClientBuilder().WithScheme(scheme).WithObjects(parent)
			for _, p := range tt.profiles {
				builder = builder.WithObjects(p)
			}

			r := NewSonarQualityProfileReconciler(builder.Build(), scheme, nil)

			got := make([]string, 0, len(tt.want))

			for _, req := range r.mapToChildProfiles(context.Background(), parent) {
				require.Equal(t, "ns", req.Namespace)

				got = append(got, req.Name)
			}

			require.ElementsMatch(t, tt.want, got)
		})
	}
}
