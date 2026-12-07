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
