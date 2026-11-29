package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/intentions-cli/internal/store"
)

// httpWorkspace is a fresh workspace whose only attribution default is the
// author, with no harness from flags, environment or intentions.yaml.
func httpWorkspace(t *testing.T) *store.Workspace {
	t.Helper()
	cfg := store.NewConfig()
	cfg.Format = harnessFormat
	cfg.Defaults.Source.Author = ada
	cfg.Defaults.Subject = ada
	cfg.Resolver.Timezone = "Australia/Melbourne"
	ws, _, err := store.Init(filepath.Join(t.TempDir(), "planning"), cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{EnvAuthor, EnvHarness, EnvModel} {
		t.Setenv(k, "")
	}
	t.Setenv(EnvNow, rnow)
	return ws
}

// bearerTransport adds a bearer token to every request.
type bearerTransport struct{ token string }

func (b bearerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.token)
	return http.DefaultTransport.RoundTrip(r)
}

// connectHTTP opens a session to base/mcp as a client named name.
func connectHTTP(t *testing.T, base, name, token string) (*sdk.ClientSession, error) {
	t.Helper()
	tr := &sdk.StreamableClientTransport{Endpoint: base + "/mcp"}
	if token != "" {
		tr.HTTPClient = &http.Client{Transport: bearerTransport{token}}
	}
	cs, err := sdk.NewClient(&sdk.Implementation{Name: name, Version: "1"}, nil).Connect(context.Background(), tr, nil)
	if err == nil {
		t.Cleanup(func() { _ = cs.Close() })
	}
	return cs, err
}

func mustConnect(t *testing.T, base, name, token string) *sdk.ClientSession {
	t.Helper()
	cs, err := connectHTTP(t, base, name, token)
	if err != nil {
		t.Fatalf("connect %s: %v", name, err)
	}
	return cs
}

func httpServer(t *testing.T, ws *store.Workspace, token string) *httptest.Server {
	t.Helper()
	srv := New(Options{Workspace: ws, Version: "test", Remote: true})
	ts := httptest.NewServer(srv.HTTPHandler(token))
	t.Cleanup(ts.Close)
	return ts
}

// stdioSession connects a client named name to a second, stdio-style server
// on ws.
func stdioSession(t *testing.T, ws *store.Workspace, name string) *sdk.ClientSession {
	t.Helper()
	local := New(Options{Workspace: ws, Version: "test"})
	st, ct := sdk.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = local.Run(ctx, st) }()
	cs, err := sdk.NewClient(&sdk.Implementation{Name: name, Version: "1"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

// callTool returns the structured result and whether it is an error.
func callTool(t *testing.T, cs *sdk.ClientSession, name string, args map[string]any) (map[string]any, bool) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: protocol error: %v", name, err)
	}
	b, _ := json.Marshal(res.StructuredContent)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	return m, res.IsError
}

func mustCall(t *testing.T, cs *sdk.ClientSession, name string, args map[string]any) map[string]any {
	t.Helper()
	m, isErr := callTool(t, cs, name, args)
	if isErr {
		t.Fatalf("%s: %v", name, m)
	}
	return m
}

func indexClean(t *testing.T, ws *store.Workspace) bool {
	t.Helper()
	g, err := ws.Load()
	if err != nil {
		t.Fatal(err)
	}
	committed, err := ws.ReadIndex()
	if err != nil {
		t.Fatal(err)
	}
	return store.Compare(committed, store.Rebuild(g)).Empty()
}

func intentionFiles(t *testing.T, ws *store.Workspace) int {
	t.Helper()
	m, err := filepath.Glob(filepath.Join(ws.Root, "intentions", "*.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return len(m)
}

func TestHTTPMatchesStdio(t *testing.T) {
	ws := httpWorkspace(t)
	ts := httpServer(t, ws, "")
	hc := mustConnect(t, ts.URL, "remote", "")
	// Instructions are a startup snapshot, so both servers start before any write.
	sc := stdioSession(t, ws, "local")
	mustCall(t, hc, "intention_add", map[string]any{"title": "Write the report", "duration": "PT2H", "window": map[string]any{"calendar": "2026-W38"}})

	ht, err := hc.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	stt, err := sc.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ht.Tools, stt.Tools) {
		t.Error("tools differ between HTTP and stdio")
	}
	if hc.InitializeResult().Instructions != sc.InitializeResult().Instructions {
		t.Error("instructions differ between HTTP and stdio")
	}
	h, s := mustCall(t, hc, "intention_list", map[string]any{}), mustCall(t, sc, "intention_list", map[string]any{})
	if !reflect.DeepEqual(h, s) || int(h["count"].(float64)) != 1 {
		t.Errorf("intention_list differs:\nhttp  %v\nstdio %v", h, s)
	}
}

// post sends an initialize request to /mcp with the given Authorization.
func post(t *testing.T, url, auth string) int {
	t.Helper()
	body := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"raw","version":"1"}}}`
	req, _ := http.NewRequest(http.MethodPost, url+"/mcp", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	_, _ = io.Copy(io.Discard, res.Body)
	if res.StatusCode == http.StatusUnauthorized && !strings.HasPrefix(res.Header.Get("WWW-Authenticate"), "Bearer") {
		t.Errorf("401 without a Bearer challenge: %q", res.Header.Get("WWW-Authenticate"))
	}
	return res.StatusCode
}

func TestHTTPToken(t *testing.T) {
	ws := httpWorkspace(t)
	ts := httpServer(t, ws, "s3cret")
	for _, auth := range []string{"", "Bearer wrong", "Bearer s3cre", "Basic s3cret", "Bearer "} {
		if code := post(t, ts.URL, auth); code != http.StatusUnauthorized {
			t.Errorf("Authorization %q: got %d, want 401", auth, code)
		}
	}
	if code := post(t, ts.URL, "Bearer s3cret"); code != http.StatusOK {
		t.Errorf("correct token: got %d", code)
	}
	if _, err := connectHTTP(t, ts.URL, "c", "wrong"); err == nil {
		t.Error("connected with a wrong token")
	}
	cs := mustConnect(t, ts.URL, "c", "s3cret")
	tools, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	local, err := stdioSession(t, ws, "local").ListTools(context.Background(), nil)
	if err != nil || len(tools.Tools) != len(local.Tools) {
		t.Errorf("tools over HTTP %d, over stdio %d (%v)", len(tools.Tools), len(local.Tools), err)
	}
}

func TestHTTPTokenlessLoopbackServes(t *testing.T) {
	ws := httpWorkspace(t)
	ts := httpServer(t, ws, "") // httptest listens on 127.0.0.1
	if code := post(t, ts.URL, ""); code != http.StatusOK {
		t.Errorf("tokenless loopback: got %d", code)
	}
}

func TestIsLoopback(t *testing.T) {
	for addr, want := range map[string]bool{
		"127.0.0.1:8080": true, "[::1]:8080": true, "localhost:8080": true, "LOCALHOST:1": true,
		":8080": false, "0.0.0.0:8080": false, "[::]:8080": false, "10.0.0.1:80": false, "example.com:80": false,
	} {
		got, err := IsLoopback(addr)
		if err != nil || got != want {
			t.Errorf("IsLoopback(%q) = %v, %v; want %v", addr, got, err, want)
		}
	}
	if _, err := IsLoopback("8080"); err == nil {
		t.Error("a bare port without a colon was accepted")
	}
}

func TestHealthzAndUnknownPaths(t *testing.T) {
	ws := httpWorkspace(t)
	ts := httpServer(t, ws, "s3cret")
	res, err := http.Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	var body map[string]any
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 || !reflect.DeepEqual(body, map[string]any{"status": "ok", "version": "test"}) {
		t.Errorf("healthz: %d %v", res.StatusCode, body)
	}
	for _, p := range []string{"/", "/mcp/", "/healthz/x", "/sse"} {
		r, err := http.Get(ts.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		_ = r.Body.Close()
		if r.StatusCode != http.StatusNotFound {
			t.Errorf("%s: got %d, want 404", p, r.StatusCode)
		}
	}
}

func TestHTTPSessionsShareWriteLock(t *testing.T) {
	ws := httpWorkspace(t)
	ts := httpServer(t, ws, "")
	a := mustConnect(t, ts.URL, "a", "")
	b := mustConnect(t, ts.URL, "b", "")
	var wg sync.WaitGroup
	for _, cs := range []*sdk.ClientSession{a, b} {
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "intention_add", Arguments: map[string]any{"title": "Parallel"}})
				if err != nil || res.IsError {
					t.Errorf("add: %v %v", err, res)
				}
			}()
		}
	}
	wg.Wait()
	if n := intentionFiles(t, ws); n != 20 {
		t.Errorf("expected 20 intentions, got %d", n)
	}
	if !indexClean(t, ws) {
		t.Error("index drifted after concurrent adds from two sessions")
	}
}

func harnessOf(t *testing.T, cs *sdk.ClientSession) any {
	t.Helper()
	r := mustCall(t, cs, "intention_add", map[string]any{"title": "Whose is this"})
	return obj(r)["source"].(map[string]any)["harness"]
}

func TestHTTPSessionHarness(t *testing.T) {
	ws := httpWorkspace(t)
	ts := httpServer(t, ws, "")
	exec := mustConnect(t, ts.URL, "executive", "")
	back := mustConnect(t, ts.URL, "backend", "")
	anon := mustConnect(t, ts.URL, "", "")
	blank := mustConnect(t, ts.URL, "   ", "")
	placeholder := mustConnect(t, ts.URL, "${user_config.harness}", "")
	for _, c := range []struct {
		cs   *sdk.ClientSession
		want string
	}{{exec, "executive"}, {back, "backend"}, {anon, RemoteHarness}, {blank, RemoteHarness}, {placeholder, RemoteHarness}} {
		if got := harnessOf(t, c.cs); got != c.want {
			t.Errorf("harness %v, want %s", got, c.want)
		}
	}
	// An explicit default still wins over the remote default.
	t.Setenv(EnvHarness, "configured")
	if got := harnessOf(t, anon); got != "configured" {
		t.Errorf("INTENTIONS_HARNESS: harness %v", got)
	}
	// Over stdio a nameless client still leaves the harness unset.
	t.Setenv(EnvHarness, "")
	if got := harnessOf(t, stdioSession(t, ws, "")); got != nil {
		t.Errorf("stdio nameless harness: %v", got)
	}
}

// TestNamelessRemoteCannotFirmTerminus: a remote caller holding the token,
// naming no client and passing an author-only source, is still a harness, so
// the terminus is not firmed as the person. The same call over stdio is the
// person's, which is why the remote default matters.
func TestNamelessRemoteCannotFirmTerminus(t *testing.T) {
	ws := httpWorkspace(t)
	ts := httpServer(t, ws, "")
	anon := mustConnect(t, ts.URL, "", "")
	term := str(mustCall(t, anon, "intention_add", map[string]any{"title": "being someone who keeps their word"}), "id")
	path := filepath.Join(ws.Root, "intentions", term+".yaml")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out, isErr := callTool(t, anon, "intention_firm", map[string]any{"id": term, "source": map[string]any{"author": ada}})
	if !isErr || out["error"].(map[string]any)["code"] != "refused" {
		t.Fatalf("nameless remote firmed a terminus: %v", out)
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Error("terminus file changed after a refused firm")
	}
	if r := mustCall(t, stdioSession(t, ws, ""), "intention_firm", map[string]any{"id": term, "source": map[string]any{"author": ada}}); obj(r)["stability"] != "firm" {
		t.Errorf("stdio person's firm: %v", r)
	}
}

// TestRunHTTPShutdownFinishesWrite holds the write lock so an intention_add
// is in flight when shutdown begins, then releases it: the call completes and
// RunHTTP returns nil.
func TestRunHTTPShutdownFinishesWrite(t *testing.T) {
	ws := httpWorkspace(t)
	srv := New(Options{Workspace: ws, Version: "test", Remote: true})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- srv.RunHTTP(ctx, ln, "") }()
	cs := mustConnect(t, "http://"+ln.Addr().String(), "c", "")

	srv.mu.Lock()
	called := make(chan error, 1)
	go func() {
		res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "intention_add", Arguments: map[string]any{"title": "In flight"}})
		if err == nil && res.IsError {
			err = io.ErrUnexpectedEOF
		}
		called <- err
	}()
	time.Sleep(200 * time.Millisecond) // the call is now waiting on the lock
	cancel()
	select {
	case err := <-done:
		t.Fatalf("RunHTTP returned with a call in flight: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
	srv.mu.Unlock()
	if err := <-called; err != nil {
		t.Errorf("in-flight call: %v", err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("RunHTTP: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("RunHTTP did not return after the call finished")
	}
	if n := intentionFiles(t, ws); n != 1 {
		t.Errorf("expected 1 intention, got %d", n)
	}
	if !indexClean(t, ws) {
		t.Error("index drifted across shutdown")
	}
}

// TestHTTPBinary runs the real binary over HTTP: the startup line names the
// version, root and address, stdout stays empty, and SIGTERM with an open
// session exits 0 promptly.
func TestHTTPBinary(t *testing.T) {
	if testing.Short() {
		t.Skip("short")
	}
	if runtime.GOOS == "windows" {
		t.Skip("no SIGTERM on windows")
	}
	bin := filepath.Join(t.TempDir(), "intentions")
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/intentions").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	ws := httpWorkspace(t)
	cmd := exec.Command(bin, "serve", "--mcp", "--workspace", ws.Root, "--http", "127.0.0.1:0")
	var stdout strings.Builder
	cmd.Stdout = &stdout
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(stderr).ReadString('\n')
	if err != nil {
		t.Fatalf("startup line: %v", err)
	}
	for _, want := range []string{"intentions ", ws.Root, "over http at 127.0.0.1:", "no token"} {
		if !strings.Contains(line, want) {
			t.Errorf("startup line %q lacks %q", line, want)
		}
	}
	addr := strings.TrimSuffix(strings.Fields(strings.SplitN(line, " at ", 2)[1])[0], "/mcp,")
	cs := mustConnect(t, "http://"+addr, "c", "")
	if _, err := cs.ListTools(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_ = cmd.Process.Signal(syscall.SIGTERM)
	if err := cmd.Wait(); err != nil {
		t.Errorf("exit after SIGTERM: %v", err)
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("shutdown took %v with an idle session", d)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout not empty: %q", stdout.String())
	}
}
