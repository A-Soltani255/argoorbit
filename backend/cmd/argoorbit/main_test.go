package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func TestLogScope(t *testing.T) {
	var providerCalls atomic.Int32
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		providerCalls.Add(1)
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		filters := body["query"].(map[string]any)["bool"].(map[string]any)["filter"].([]any)
		want := []any{
			map[string]any{"term": map[string]any{"cluster": "east"}},
			map[string]any{"term": map[string]any{"namespace": "apps"}},
			map[string]any{"terms": map[string]any{"uid": []any{"uid1"}}},
			map[string]any{"range": map[string]any{"time": map[string]any{"gte": "now-1h", "lte": "now"}}},
			map[string]any{"match_phrase": map[string]any{"message": "error"}},
		}
		if !reflect.DeepEqual(filters, want) {
			t.Errorf("filters = %v, want %v", filters, want)
		}
		w.Write([]byte(`{"hits":{"hits":[{"fields":{"message":["hello"],"private":["sensitive"]}}]}}`))
	}))
	defer upstream.Close()
	s := server{Config{upstream.URL, "logs", "time", "message", "cluster", "namespace", "uid", map[string]Scope{"argocd:api": {"ops", "east", "apps", []string{"uid1"}}}}, upstream.Client(), "proxy-key", "", make(chan struct{}, 1)}
	for _, tc := range []struct {
		name, header string
		values       []string
		code         int
	}{
		{name: "authorized name destination", code: http.StatusOK},
		{"missing proxy key", "X-ArgoOrbit-Proxy-Key", nil, http.StatusForbidden},
		{"duplicate proxy key", "X-ArgoOrbit-Proxy-Key", []string{"proxy-key", "other"}, http.StatusForbidden},
		{"other application", "Argocd-Application-Name", []string{"other:api"}, http.StatusForbidden},
		{"duplicate application", "Argocd-Application-Name", []string{"argocd:api", "other:api"}, http.StatusForbidden},
		{"other project", "Argocd-Project-Name", []string{"other"}, http.StatusForbidden},
		{"duplicate project", "Argocd-Project-Name", []string{"ops", "other"}, http.StatusForbidden},
		{"missing cluster name", "Argocd-Target-Cluster-Name", nil, http.StatusForbidden},
		{"other cluster", "Argocd-Target-Cluster-Name", []string{"west"}, http.StatusForbidden},
		{"duplicate cluster name", "Argocd-Target-Cluster-Name", []string{"east", "east"}, http.StatusForbidden},
		{"conflicting destination headers", "Argocd-Target-Cluster-URL", []string{"https://cluster.example"}, http.StatusForbidden},
		{"empty destination URL header", "Argocd-Target-Cluster-URL", []string{""}, http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := providerCalls.Load()
			r := httptest.NewRequest("GET", "/v1/logs?q=error", nil)
			r.Header.Set("X-ArgoOrbit-Proxy-Key", "proxy-key")
			r.Header.Set("Argocd-Application-Name", "argocd:api")
			r.Header.Set("Argocd-Project-Name", "ops")
			r.Header.Set("Argocd-Target-Cluster-Name", "east")
			r.Header.Del(tc.header)
			for _, value := range tc.values {
				r.Header.Add(tc.header, value)
			}
			w := httptest.NewRecorder()
			s.logs(w, r)
			if w.Code != tc.code || strings.Contains(w.Body.String(), "sensitive") {
				t.Errorf("status %d body %s", w.Code, w.Body.String())
			}
			wantCalls := int32(0)
			if tc.code == http.StatusOK {
				wantCalls = 1
				if !strings.Contains(w.Body.String(), "hello") {
					t.Errorf("authorized log missing from body %s", w.Body.String())
				}
			}
			if calls := providerCalls.Load() - before; calls != wantCalls {
				t.Errorf("provider calls = %d, want %d", calls, wantCalls)
			}
		})
	}
}
