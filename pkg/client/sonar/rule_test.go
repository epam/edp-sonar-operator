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
	assert.Equal(t, ActiveRule{
		Key: "java:S1", Severity: "MAJOR", Inherit: InheritanceInherited, Params: map[string]string{},
	}, rules[0])
	assert.Equal(t, ActiveRule{
		Key: "java:S2", Severity: "CRITICAL", Inherit: InheritanceNone, Params: map[string]string{"a": "1", "b": "2"},
	}, rules[1])
	assert.Equal(t, ActiveRule{
		Key: "java:S3", Severity: "MINOR", Inherit: InheritanceOverrides, Params: map[string]string{},
	}, rules[2])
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

func TestClient_GetQualityProfileActiveRules_TotalSources(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// totalFields is the part of the response that carries the total number of rules.
		totalFields string
		wantPages   int
	}{
		{name: "only paging.total", totalFields: `"paging":{"pageIndex":%d,"pageSize":2,"total":3}`, wantPages: 2},
		{name: "only top-level total", totalFields: `"total":3,"p":%d`, wantPages: 2},
		{name: "no total, stops on an empty page", totalFields: `"p":%d`, wantPages: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var (
				mu    sync.Mutex
				pages int
			)

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				pages++
				mu.Unlock()

				p, err := strconv.Atoi(r.URL.Query().Get("p"))
				require.NoError(t, err)

				rules := map[int]string{1: `{"key":"r1"},{"key":"r2"}`, 2: `{"key":"r3"}`}[p]

				w.Header().Set("Content-Type", "application/json")
				_, err = fmt.Fprintf(w, `{`+tt.totalFields+`,"rules":[%s]}`, p, rules)
				require.NoError(t, err)
			}))
			defer server.Close()

			rules, err := NewClient(server.URL, "user", "password").
				GetQualityProfileActiveRules(context.Background(), "prof-key")
			require.NoError(t, err)
			assert.Len(t, rules, 3)
			assert.Equal(t, tt.wantPages, pages)
		})
	}
}

func TestParseRuleParams(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		params string
		want   map[string]string
	}{
		{name: "empty", params: "", want: map[string]string{}},
		{name: "plain", params: "a=1;b=2", want: map[string]string{"a": "1", "b": "2"}},
		{
			name:   "surrounding quotes are removed",
			params: `max="3";format="^[A-Z]+$"`,
			want:   map[string]string{"max": "3", "format": "^[A-Z]+$"},
		},
		{name: "only one pair of quotes is removed", params: `a=""x""`, want: map[string]string{"a": `"x"`}},
		{name: "unbalanced quote is kept", params: `a="x`, want: map[string]string{"a": `"x`}},
		{
			name:   "';' inside quotes does not split",
			params: `sep=";";max="3"`,
			want:   map[string]string{"sep": ";", "max": "3"},
		},
		{name: "only the first '=' splits", params: `expr="a=b";max=3`, want: map[string]string{"expr": "a=b", "max": "3"}},
		{name: "empty value", params: "a=;b=2", want: map[string]string{"a": "", "b": "2"}},
		{name: "empty items are skipped", params: "a=1;;b=2;", want: map[string]string{"a": "1", "b": "2"}},
		{name: "key is trimmed", params: " a =1", want: map[string]string{"a": "1"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, ParseRuleParams(tt.params))
		})
	}
}

func TestClient_GetQualityProfileActiveRules_NoInheritField(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`{"total":1,"rules":[{"key":"java:S1"}],
			"actives":{"java:S1":[{"qProfile":"prof-key","severity":"MAJOR","params":[]}]}}`))
		require.NoError(t, err)
	}))
	defer server.Close()

	rules, err := NewClient(server.URL, "user", "password").
		GetQualityProfileActiveRules(context.Background(), "prof-key")
	require.NoError(t, err)
	require.Len(t, rules, 1)
	assert.Equal(t, InheritanceNone, rules[0].Inherit)
}
