package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// TestStatusesAndArguments drives the handler with a fake caller: each error
// code maps to its status, a failed call is a server fault, and the query
// becomes the tool's typed arguments.
func TestStatusesAndArguments(t *testing.T) {
	var gotTool string
	var gotArgs map[string]any
	reply := func(code string) Caller {
		return func(_ context.Context, tool string, args map[string]any) (map[string]any, bool, error) {
			gotTool, gotArgs = tool, args
			switch code {
			case "":
				return map[string]any{"ok": true}, false, nil
			case "call failed":
				return nil, false, errors.New("broken pipe")
			}
			return map[string]any{"error": map[string]any{"code": code, "message": "m"}}, true, nil
		}
	}
	for code, status := range map[string]int{"": 200, "usage": 400, "invalid": 400, "not_found": 404, "refused": 500, "runtime": 500, "call failed": 500} {
		rec := httptest.NewRecorder()
		Handler(reply(code), "v").ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/status", nil))
		if rec.Code != status {
			t.Errorf("%q: status %d, want %d", code, rec.Code, status)
		}
		if code == "call failed" {
			var body map[string]map[string]string
			_ = json.Unmarshal(rec.Body.Bytes(), &body)
			if body["error"]["code"] != "runtime" {
				t.Errorf("a failed call: %s", rec.Body)
			}
		}
	}
	rec := httptest.NewRecorder()
	Handler(reply(""), "v").ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/flags?id=a&id=b&scope=personal", nil))
	if gotTool != "check" || !reflect.DeepEqual(gotArgs, map[string]any{"ids": []string{"a", "b"}, "scope": "personal"}) {
		t.Errorf("flags: %s %v", gotTool, gotArgs)
	}
	Handler(reply(""), "v").ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/intentions/int_1?now=2026-01-01T00:00:00Z", nil))
	if gotTool != "intention_show" || !reflect.DeepEqual(gotArgs, map[string]any{"id": "int_1", "now": "2026-01-01T00:00:00Z"}) {
		t.Errorf("show: %s %v", gotTool, gotArgs)
	}
	Handler(reply(""), "v").ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/intentions?placed=true&retired=false", nil))
	if !reflect.DeepEqual(gotArgs, map[string]any{"placed": true, "retired": false}) {
		t.Errorf("booleans: %v", gotArgs)
	}
}
