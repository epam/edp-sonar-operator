package sonar

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_DeleteQualityProfile(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		serverResponse int
		wantErr        bool
	}{
		{name: "deleted", serverResponse: http.StatusNoContent},
		{name: "server error", serverResponse: http.StatusBadRequest, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/api/qualityprofiles/delete", r.URL.Path)
				require.NoError(t, r.ParseForm())
				assert.Equal(t, "My Profile", r.FormValue("qualityProfile"))
				assert.Equal(t, "java", r.FormValue("language"))
				assert.Empty(t, r.FormValue("name"))

				w.WriteHeader(tt.serverResponse)
			}))
			defer server.Close()

			err := NewClient(server.URL, "user", "password").
				DeleteQualityProfile(context.Background(), "My Profile", "java")

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "failed to delete quality profile")

				return
			}

			require.NoError(t, err)
		})
	}
}

func TestClient_ChangeQualityProfileParent(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/qualityprofiles/change_parent", r.URL.Path)
		require.NoError(t, r.ParseForm())
		assert.Equal(t, "New way", r.FormValue("qualityProfile"))
		assert.Equal(t, "java", r.FormValue("language"))
		assert.Equal(t, "Sonar way", r.FormValue("parentQualityProfile"))

		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	require.NoError(t, NewClient(server.URL, "user", "password").
		ChangeQualityProfileParent(context.Background(), "New way", "java", "Sonar way"))
}

func TestClient_ChangeQualityProfileParent_Error(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	err := NewClient(server.URL, "user", "password").
		ChangeQualityProfileParent(context.Background(), "New way", "java", "Sonar way")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to change quality profile parent")
}

func TestClient_GetQualityProfile(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "java", r.URL.Query().Get("language"))
		// SonarQube omits parentName when the search is filtered by qualityProfile.
		assert.False(t, r.URL.Query().Has("qualityProfile"))

		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`{"profiles":[
			{"key":"k-other","name":"Other","language":"java"},
			{"key":"k-java","name":"New way","language":"java","parentKey":"k-parent","parentName":"Sonar way"}]}`))
		require.NoError(t, err)
	}))
	defer server.Close()

	c := NewClient(server.URL, "user", "password")

	got, err := c.GetQualityProfile(context.Background(), "New way", "java")
	require.NoError(t, err)
	assert.Equal(t, "k-java", got.Key)
	assert.Equal(t, "k-parent", got.ParentKey)
	assert.Equal(t, "Sonar way", got.ParentName)

	_, err = c.GetQualityProfile(context.Background(), "Missing", "java")
	require.Error(t, err)
	assert.True(t, IsErrNotFound(err))
}

func TestClient_ResetQualityProfileRule(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/qualityprofiles/activate_rule", r.URL.Path)
		require.NoError(t, r.ParseForm())
		assert.Equal(t, "pk", r.PostForm.Get("key"))
		assert.Equal(t, "java:S1", r.PostForm.Get("rule"))
		assert.Equal(t, "true", r.PostForm.Get("reset"))
		assert.False(t, r.PostForm.Has("severity"))
		assert.False(t, r.PostForm.Has("params"))

		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	require.NoError(t, NewClient(server.URL, "user", "password").
		ResetQualityProfileRule(context.Background(), "pk", "java:S1"))
}

func TestClient_ResetQualityProfileRule_Error(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	err := NewClient(server.URL, "user", "password").
		ResetQualityProfileRule(context.Background(), "pk", "java:S1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to reset rule java:S1")
}

func TestClient_ActivateQualityProfileRule(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		rule         Rule
		wantSeverity string
		wantParams   string
		hasSeverity  bool
		hasParams    bool
	}{
		{
			name: "empty severity and params are omitted",
			rule: Rule{Rule: "java:S1", Severity: "", Params: ""},
		},
		{
			name:         "severity and params are sent when set",
			rule:         Rule{Rule: "java:S1", Severity: "MAJOR", Params: `max="3"`},
			wantSeverity: "MAJOR",
			wantParams:   `max="3"`,
			hasSeverity:  true,
			hasParams:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/api/qualityprofiles/activate_rule", r.URL.Path)
				require.NoError(t, r.ParseForm())
				assert.Equal(t, "pk", r.PostForm.Get("key"))
				assert.Equal(t, "java:S1", r.PostForm.Get("rule"))
				assert.Equal(t, tt.hasSeverity, r.PostForm.Has("severity"))
				assert.Equal(t, tt.wantSeverity, r.PostForm.Get("severity"))
				assert.Equal(t, tt.hasParams, r.PostForm.Has("params"))
				assert.Equal(t, tt.wantParams, r.PostForm.Get("params"))

				w.WriteHeader(http.StatusNoContent)
			}))
			defer server.Close()

			require.NoError(t, NewClient(server.URL, "user", "password").
				ActivateQualityProfileRule(context.Background(), "pk", tt.rule))
		})
	}
}
