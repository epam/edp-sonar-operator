package sonar

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_GetQualityProfileActiveRules_Actives(t *testing.T) {
	t.Parallel()

	var (
		mu    sync.Mutex
		pages []string
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "/api/rules/search", r.URL.Path)
		assert.Equal(t, "prof-key", q.Get("qprofile"))
		assert.Equal(t, "true", q.Get("activation"))
		assert.Equal(t, "actives", q.Get("f"))
		assert.Equal(t, "500", q.Get("ps"))

		mu.Lock()
		pages = append(pages, q.Get("p"))
		mu.Unlock()

		var body string

		switch q.Get("p") {
		case "1":
			body = `{"total":3,"p":1,"ps":500,"rules":[{"key":"java:S1"},{"key":"java:S2"}],
				"actives":{
					"java:S1":[{"qProfile":"prof-key","inherit":"INHERITED","severity":"MAJOR","params":[]}],
					"java:S2":[{"qProfile":"prof-key","inherit":"NONE","severity":"CRITICAL",
						"params":[{"key":"b","value":"2"},{"key":"a","value":"1"}]}]}}`
		case "2":
			body = `{"total":3,"p":2,"ps":500,"rules":[{"key":"java:S3"}],
				"actives":{"java:S3":[{"qProfile":"prof-key","inherit":"OVERRIDES","severity":"MINOR","params":[]}]}}`
		default:
			w.WriteHeader(http.StatusBadRequest)

			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(body))
		require.NoError(t, err)
	}))
	defer server.Close()

	rules, err := NewClient(server.URL, "user", "password").
		GetQualityProfileActiveRules(context.Background(), "prof-key")
	require.NoError(t, err)
	require.Len(t, rules, 3)

	assert.Equal(t, []string{"1", "2"}, pages)
	assert.Equal(t, Rule{Key: "java:S1", Severity: "MAJOR", Inherit: InheritInherited}, rules[0])
	assert.Equal(t, Rule{Key: "java:S2", Severity: "CRITICAL", Inherit: InheritNone, Params: "a=1;b=2"}, rules[1])
	assert.Equal(t, Rule{Key: "java:S3", Severity: "MINOR", Inherit: InheritOverrides}, rules[2])
}

func TestClient_GetQualityProfileActiveRules_Pagination(t *testing.T) {
	t.Parallel()

	const total = 638

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := strconv.Atoi(r.URL.Query().Get("p"))
		require.NoError(t, err)

		start, end := (p-1)*500, min(p*500, total)
		items := make([]string, 0, max(end-start, 0))

		for i := start; i < end; i++ {
			items = append(items, fmt.Sprintf(`{"key":"r%d"}`, i))
		}

		w.Header().Set("Content-Type", "application/json")
		_, err = fmt.Fprintf(w, `{"total":%d,"p":%d,"ps":500,"rules":[%s]}`, total, p, strings.Join(items, ","))
		require.NoError(t, err)
	}))
	defer server.Close()

	rules, err := NewClient(server.URL, "user", "password").
		GetQualityProfileActiveRules(context.Background(), "prof-key")
	require.NoError(t, err)
	assert.Len(t, rules, total)
	assert.Equal(t, "r637", rules[total-1].Key)
}

func TestClient_GetQualityProfileActiveRules_Error(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	_, err := NewClient(server.URL, "user", "password").
		GetQualityProfileActiveRules(context.Background(), "prof-key")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get quality profile active rules")
}
