package cli

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/intentions-cli/internal/api"
	imcp "github.com/nodelogicau/intentions-cli/internal/mcp"
	"github.com/nodelogicau/intentions-cli/internal/serve"
	"github.com/nodelogicau/intentions-cli/internal/store"
)

// apiServer serves ws with MCP and the REST views, as serve --mcp --api does.
func apiServer(t *testing.T, ws, token string) (*httptest.Server, *imcp.Server) {
	t.Helper()
	w, _, err := store.Discover(ws)
	if err != nil {
		t.Fatal(err)
	}
	srv := imcp.New(imcp.Options{Workspace: w, Version: "test", Remote: true})
	h := serve.Handler(serve.Options{Version: "test", Token: token, MCP: srv.StreamableHandler(token), API: api.Handler(srv.CallRead, "test")}, nil)
	hs := httptest.NewServer(h)
	t.Cleanup(hs.Close)
	return hs, srv
}

type apiResp struct {
	status int
	header http.Header
	body   []byte
}

func (r apiResp) value(t *testing.T) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(r.body, &v); err != nil {
		t.Fatalf("body is not JSON: %v\n%s", err, r.body)
	}
	return v
}

func (r apiResp) code(t *testing.T) string {
	t.Helper()
	m, _ := r.value(t).(map[string]any)
	e, _ := m["error"].(map[string]any)
	c, _ := e["code"].(string)
	return c
}

func get(t *testing.T, method, url string, header map[string]string) apiResp {
	t.Helper()
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range header {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	return apiResp{res.StatusCode, res.Header, b}
}

// apiWorkspace has a desire, availability for the person and a room, an
// intention placed by selection with a commitment, and one left unresolved.
func apiWorkspace(t *testing.T) (ws string, ids map[string]string) {
	t.Helper()
	t.Setenv(EnvNow, rnow)
	ws = initWS(t)
	room := "https://example.com/rooms/3"
	mustOK(t, run(t, ws, "", "desire", "add", "--title", "call the accountant", "--activity", "admin"), "desire")
	mustOK(t, run(t, ws, "", "availability", "add", "--subject", ada, "--duration", "PT4H", "--calendar", "2026-09/2026-12", "--clock", "13:00/17:00", "--conditional", "meeting", "--cadence", "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"), "availability")
	mustOK(t, run(t, ws, "", "availability", "add", "--subject", room, "--duration", "PT8H", "--calendar", "2026-09/2026-12", "--clock", "08:00/18:00", "--cadence", "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"), "room")
	m := mustOK(t, run(t, ws, "", "intention", "add", "--title", "Review in room 3", "--duration", "PT1H", "--calendar", "2026-W38", "--activity", "meeting", "--party", room), "meeting")
	sel := mustOK(t, run(t, ws, "", "select", m.str("id"), "--candidate", "1"), "select")
	u := mustOK(t, run(t, ws, "", "intention", "add", "--title", "Draft the narrative", "--duration", "PT90M", "--calendar", "2026-W39"), "unresolved")
	desires := mustOK(t, run(t, ws, "", "desire", "list"), "desires").json["desires"].([]any)
	return ws, map[string]string{
		"meeting":    m.str("id"),
		"unresolved": u.str("id"),
		"commitment": sel.json["commitment"].(map[string]any)["id"].(string),
		"desire":     desires[0].(map[string]any)["id"].(string),
	}
}

// mcpCall calls tool over a real MCP session on hs's /mcp and returns its
// structured result as a plain JSON value.
func mcpCall(t *testing.T, cs *sdk.ClientSession, tool string, args map[string]any) any {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: tool, Arguments: args})
	if err != nil || res.IsError {
		t.Fatalf("%s: %v %v", tool, err, res)
	}
	b, _ := json.Marshal(res.StructuredContent)
	var v any
	_ = json.Unmarshal(b, &v)
	return v
}

func TestAPIViewsEqualMCP(t *testing.T) {
	ws, ids := apiWorkspace(t)
	hs, _ := apiServer(t, ws, "")
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil).Connect(context.Background(), &sdk.StreamableClientTransport{Endpoint: hs.URL + "/mcp"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cs.Close() }()
	cases := []struct {
		path string
		tool string
		args map[string]any
	}{
		{"/api/v1/intentions", "intention_list", nil},
		{"/api/v1/intentions?unplaced=true", "intention_list", map[string]any{"unplaced": true}},
		{"/api/v1/intentions?activity=meeting&placed=true", "intention_list", map[string]any{"activity": "meeting", "placed": true}},
		{"/api/v1/intentions/" + ids["meeting"], "intention_show", map[string]any{"id": ids["meeting"]}},
		{"/api/v1/desires", "desire_list", nil},
		{"/api/v1/desires/" + ids["desire"], "desire_show", map[string]any{"id": ids["desire"]}},
		{"/api/v1/availability", "availability_list", nil},
		{"/api/v1/availability?subject=" + ada, "availability_list", map[string]any{"subject": ada}},
		{"/api/v1/commitments", "commitment_list", nil},
		{"/api/v1/commitments?status=tentative", "commitment_list", map[string]any{"status": "tentative"}},
		{"/api/v1/commitments/" + ids["commitment"], "commitment_show", map[string]any{"id": ids["commitment"]}},
		{"/api/v1/unresolved", "unresolved", nil},
		{"/api/v1/flags", "check", nil},
		{"/api/v1/flags?id=" + ids["meeting"] + "&id=" + ids["unresolved"], "check", map[string]any{"ids": []string{ids["meeting"], ids["unresolved"]}}},
		{"/api/v1/bounds?id=" + ids["meeting"], "bounds", map[string]any{"id": ids["meeting"]}},
		{"/api/v1/validation", "validate", nil},
		{"/api/v1/status", "workspace_status", nil},
	}
	for _, c := range cases {
		r := get(t, http.MethodGet, hs.URL+c.path, nil)
		if r.status != http.StatusOK || !strings.HasPrefix(r.header.Get("Content-Type"), "application/json") {
			t.Errorf("%s: %d %s", c.path, r.status, r.body)
			continue
		}
		want := mcpCall(t, cs, c.tool, c.args)
		if got := r.value(t); !reflect.DeepEqual(got, want) {
			wb, _ := json.Marshal(want)
			t.Errorf("%s differs from %s\n got: %s\nwant: %s", c.path, c.tool, r.body, wb)
		}
	}
	// Where the tool equals the CLI, so does the view.
	cli := mustOK(t, run(t, ws, "", "intention", "list"), "intention list")
	var want any
	_ = json.Unmarshal([]byte(cli.stdout), &want)
	if got := get(t, http.MethodGet, hs.URL+"/api/v1/intentions", nil).value(t); !reflect.DeepEqual(got, want) {
		t.Error("/api/v1/intentions differs from intention list --json")
	}
}

func TestAPIErrors(t *testing.T) {
	ws, ids := apiWorkspace(t)
	hs, srv := apiServer(t, ws, "")
	cases := []struct {
		path, code string
		status     int
		mentions   string
	}{
		{"/api/v1/intentions?subjet=x", "usage", 400, "subjet"},
		{"/api/v1/intentions?subject=a&subject=b", "usage", 400, "subject"},
		{"/api/v1/intentions?retired=yes", "usage", 400, "retired"},
		{"/api/v1/commitments?status=maybe", "usage", 400, "status"},
		{"/api/v1/intentions/int_nothere", "not_found", 404, "int_nothere"},
		{"/api/v1/commitments/" + ids["meeting"], "usage", 400, ""},
		{"/api/v1/nothing", "not_found", 404, "/api/v1/nothing"},
		{"/api/v1/openapi.json?x=1", "usage", 400, "x"},
	}
	for _, c := range cases {
		r := get(t, http.MethodGet, hs.URL+c.path, nil)
		if r.status != c.status || r.code(t) != c.code || !strings.Contains(string(r.body), c.mentions) {
			t.Errorf("%s: %d %s; want %d %s naming %q", c.path, r.status, r.body, c.status, c.code, c.mentions)
		}
	}
	r := get(t, http.MethodPost, hs.URL+"/api/v1/intentions", nil)
	if r.status != http.StatusMethodNotAllowed || r.header.Get("Allow") != "GET, HEAD" || r.code(t) != "method_not_allowed" {
		t.Errorf("POST: %d %v %s", r.status, r.header, r.body)
	}
	if _, _, err := srv.CallRead(context.Background(), "intention_add", map[string]any{"title": "x"}); err == nil {
		t.Error("CallRead ran a writing tool")
	}
}

func TestAPICaching(t *testing.T) {
	ws, _ := apiWorkspace(t)
	hs, _ := apiServer(t, ws, "")
	url := hs.URL + "/api/v1/intentions"
	a := get(t, http.MethodGet, url, nil)
	etag := a.header.Get("ETag")
	if etag == "" || a.header.Get("Cache-Control") != "no-cache" {
		t.Fatalf("headers: %v", a.header)
	}
	if b := get(t, http.MethodGet, url, nil); string(b.body) != string(a.body) || b.header.Get("ETag") != etag {
		t.Error("the same view of an unchanged workspace differs")
	}
	if r := get(t, http.MethodGet, url, map[string]string{"If-None-Match": etag}); r.status != http.StatusNotModified || len(r.body) != 0 {
		t.Errorf("revalidate: %d %q", r.status, r.body)
	}
	if r := get(t, http.MethodHead, url, nil); r.status != http.StatusOK || len(r.body) != 0 || r.header.Get("ETag") != etag {
		t.Errorf("HEAD: %d %v", r.status, r.header)
	}
	mustOK(t, run(t, ws, "", "intention", "add", "--title", "Another", "--duration", "PT1H", "--calendar", "2026-W40"), "add")
	if r := get(t, http.MethodGet, url, map[string]string{"If-None-Match": etag}); r.status != http.StatusOK || r.header.Get("ETag") == etag {
		t.Errorf("after a write: %d %s", r.status, r.header.Get("ETag"))
	}
}

func TestAPIAuthAndEnablement(t *testing.T) {
	ws, _ := apiWorkspace(t)
	hs, _ := apiServer(t, ws, "s3cret")
	r := get(t, http.MethodGet, hs.URL+"/api/v1/status", nil)
	if r.status != http.StatusUnauthorized || r.code(t) != "unauthorized" || r.header.Get("WWW-Authenticate") == "" {
		t.Errorf("no token: %d %v %s", r.status, r.header, r.body)
	}
	if r := get(t, http.MethodGet, hs.URL+"/api/v1/status", map[string]string{"Authorization": "Bearer s3cret", "Host": "planning.example"}); r.status != http.StatusOK {
		t.Errorf("token, proxied Host: %d %s", r.status, r.body)
	}
	if r := get(t, http.MethodGet, hs.URL+"/healthz", nil); r.status != http.StatusOK {
		t.Errorf("healthz: %d", r.status)
	}

	open, _ := apiServer(t, ws, "")
	if r := get(t, http.MethodGet, open.URL+"/api/v1/status", map[string]string{"Host": "evil.example"}); r.status != http.StatusForbidden || r.code(t) != "forbidden" {
		t.Errorf("rebinding: %d %s", r.status, r.body)
	}

	w, _, err := store.Discover(ws)
	if err != nil {
		t.Fatal(err)
	}
	mcpOnly := httptest.NewServer(imcp.New(imcp.Options{Workspace: w, Version: "test", Remote: true}).HTTPHandler(""))
	defer mcpOnly.Close()
	if r := get(t, http.MethodGet, mcpOnly.URL+"/api/v1/status", nil); r.status != http.StatusNotFound {
		t.Errorf("without --api: %d", r.status)
	}
}

func TestAPIDocumentMatchesRoutes(t *testing.T) {
	ws, _ := apiWorkspace(t)
	hs, _ := apiServer(t, ws, "")
	r := get(t, http.MethodGet, hs.URL+"/api/v1/openapi.json", nil)
	doc, _ := r.value(t).(map[string]any)
	if doc["openapi"] != "3.1.0" || doc["info"].(map[string]any)["version"] != "test" {
		t.Errorf("document: %v", doc["info"])
	}
	var paths []string
	for p, op := range doc["paths"].(map[string]any) {
		paths = append(paths, p)
		if op.(map[string]any)["get"] == nil {
			t.Errorf("%s has no get", p)
		}
	}
	want := api.Routes()
	slices.Sort(paths)
	slices.Sort(want)
	if !slices.Equal(paths, want) {
		t.Errorf("document paths %v\nroutes %v", paths, want)
	}
}
