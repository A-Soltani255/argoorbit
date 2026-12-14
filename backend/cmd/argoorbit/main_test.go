package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLogScope(t *testing.T) {
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		filters := body["query"].(map[string]any)["bool"].(map[string]any)["filter"].([]any)
		if len(filters) != 5 {
			t.Fatal(filters)
		}
		for i, key := range []string{"cluster", "namespace", "uid"} {
			b, _ := json.Marshal(filters[i])
			if !strings.Contains(string(b), key) {
				t.Error(string(b))
			}
		}
		w.Write([]byte(`{"hits":{"hits":[{"fields":{"message":["hello"],"private":["sensitive"]}}]}}`))
	}))
	defer upstream.Close()
	s := server{Config{upstream.URL, "logs", "time", "message", "cluster", "namespace", "uid", map[string]Scope{"argocd:api": {"ops", "east", "apps", []string{"uid1"}}}}, upstream.Client(), "proxy-key", "", make(chan struct{}, 1)}
	for _, tc := range []struct {
		key, app, project string
		code              int
	}{{"", "argocd:api", "ops", 403}, {"proxy-key", "other:api", "ops", 403}, {"proxy-key", "argocd:api", "other", 403}, {"proxy-key", "argocd:api", "ops", 200}} {
		r := httptest.NewRequest("GET", "/v1/logs?q=error", nil)
		r.Header.Set("X-ArgoOrbit-Proxy-Key", tc.key)
		r.Header.Set("Argocd-Application-Name", tc.app)
		r.Header.Set("Argocd-Project-Name", tc.project)
		r.Header.Set("Argocd-Target-Cluster-Name", "east")
		w := httptest.NewRecorder()
		s.logs(w, r)
		if w.Code != tc.code || strings.Contains(w.Body.String(), "sensitive") {
			t.Errorf("status %d body %s", w.Code, w.Body.String())
		}
	}
}
