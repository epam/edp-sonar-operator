package v1alpha1

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"
)

func TestAddToScheme(t *testing.T) {
	s := runtime.NewScheme()
	require.NoError(t, AddToScheme(s))

	known := s.KnownTypes(SchemeGroupVersion)

	for _, kind := range []string{
		"Sonar",
		"SonarGroup",
		"SonarPermissionTemplate",
		"SonarProject",
		"SonarQualityGate",
		"SonarQualityProfile",
		"SonarUser",
	} {
		assert.Contains(t, known, kind)
		assert.Contains(t, known, kind+"List")
	}

	// The API client needs the meta/v1 option types in the group version.
	assert.Contains(t, known, "ListOptions")
}
