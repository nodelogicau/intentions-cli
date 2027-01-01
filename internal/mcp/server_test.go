package mcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/intentions-cli/internal/model"
	"github.com/nodelogicau/intentions-cli/internal/store"
	skill "github.com/nodelogicau/intentions-cli/skills"
)

const (
	ada  = "https://example.com/people/ada"
	room = "https://example.com/rooms/3"
	rnow = "2026-09-10T00:00:00Z"
)

type harness struct {
	t   *testing.T
	ws  *store.Workspace
	cs  *sdk.ClientSession
	srv *Server
}

// harnessFormat is the workspace format newHarness creates; tests that need
// 0.2 set it around their call.
var harnessFormat = model.Format01

func newHarness(t *testing.T, clientName string, opts Options) *harness {
	t.Helper()
	return newHarnessWith(t, clientName, opts, nil, ada)
}

// newHarnessWith is newHarness with client options (an elicitation handler,
// say) and the workspace's default author, which may be empty.
func newHarnessWith(t *testing.T, clientName string, opts Options, copts *sdk.ClientOptions, author string) *harness {
	t.Helper()
	cfg := store.NewConfig()
	cfg.Format = harnessFormat
	cfg.Defaults.Source.Author = author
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
	opts.Workspace, opts.Version = ws, "test"
	srv := New(opts)
	st, ct := sdk.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = srv.Run(ctx, st) }()
	cs, err := sdk.NewClient(&sdk.Implementation{Name: clientName, Version: "1"}, copts).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return &harness{t: t, ws: ws, cs: cs, srv: srv}
}

func (h *harness) call(name string, args map[string]any) (map[string]any, bool, string) {
	h.t.Helper()
	res, err := h.cs.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		h.t.Fatalf("%s: protocol error: %v", name, err)
	}
	text := ""
	if len(res.Content) > 0 {
		if tc, ok := res.Content[0].(*sdk.TextContent); ok {
			text = tc.Text
		}
	}
	var out map[string]any
	if res.StructuredContent != nil {
		b, _ := json.Marshal(res.StructuredContent)
		_ = json.Unmarshal(b, &out)
	}
	return out, res.IsError, text
}

// rejected asserts the call never reached the verb: the SDK refused it
// against the input schema for the missing required field.
func (h *harness) rejected(name string, args map[string]any, field string) {
	h.t.Helper()
	out, isErr, text := h.call(name, args)
	if !isErr {
		h.t.Fatalf("%s should have been rejected, got %v", name, out)
	}
	if !strings.Contains(text, "missing properties") || !strings.Contains(text, `"`+field+`"`) || out != nil {
		h.t.Errorf("%s: want a schema rejection naming %s, got %q %v", name, field, text, out)
	}
}

// firm makes an intention firm on disk by the person's own act, which no
// call through this server can do, since every call carries the client as
// harness.
func (h *harness) firm(id string) {
	h.t.Helper()
	g, err := h.ws.Load()
	if err != nil {
		h.t.Fatal(err)
	}
	obj, ok := g.Get(id)
	if !ok {
		h.t.Fatalf("firm: %s not found", id)
	}
	o := *obj.(*model.Intention)
	o.Stability, o.FirmedUnder, o.Source = "firm", "", model.Source{Author: ada}
	if err := h.ws.WriteObject(&o); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) ok(name string, args map[string]any) map[string]any {
	h.t.Helper()
	out, isErr, text := h.call(name, args)
	if isErr {
		h.t.Fatalf("%s returned error: %s", name, text)
	}
	return out
}

func (h *harness) fail(name string, args map[string]any, code string) string {
	h.t.Helper()
	out, isErr, text := h.call(name, args)
	if !isErr {
		h.t.Fatalf("%s should have failed, got %v", name, out)
	}
	if got := out["error"].(map[string]any)["code"]; got != code {
		h.t.Errorf("%s: error code %v, want %s (%s)", name, got, code, text)
	}
	return text
}

func (h *harness) file(rel string) string {
	h.t.Helper()
	b, err := os.ReadFile(filepath.Join(h.ws.Root, rel))
	if err != nil {
		h.t.Fatal(err)
	}
	return string(b)
}

func str(m map[string]any, k string) string { s, _ := m[k].(string); return s }
func obj(m map[string]any) map[string]any   { o, _ := m["object"].(map[string]any); return o }
func list(m map[string]any, k string) []any { l, _ := m[k].([]any); return l }

func TestInstructionsPromptAndTools(t *testing.T) {
	h := newHarness(t, "claude-ai", Options{})
	ins := h.cs.InitializeResult().Instructions
	for _, want := range []string{h.ws.Root, "default subject is " + ada, "Tool names are the Intentions Format's Reference Tool Set", "Workspace conventions (intentions.md)", "List before you add"} {
		if !strings.Contains(ins, want) {
			t.Errorf("instructions lack %q", want)
		}
	}
	// Every skill body, in set order, before the conventions heading.
	conventionsAt := strings.Index(ins, "## Workspace conventions (")
	prev := -1
	for _, sk := range skill.Set() {
		at := strings.Index(ins, string(sk.Body()))
		if at < 0 || at <= prev || at > conventionsAt {
			t.Errorf("instructions should carry the %s body in order before the conventions (at %d, previous %d, conventions %d)", sk.Name, at, prev, conventionsAt)
		}
		prev = at
	}
	ps, err := h.cs.ListPrompts(context.Background(), nil)
	if err != nil || len(ps.Prompts) != 1 || ps.Prompts[0].Name != PromptName {
		t.Fatalf("prompts: %v %v", ps, err)
	}
	pr, err := h.cs.GetPrompt(context.Background(), &sdk.GetPromptParams{Name: PromptName})
	if err != nil || pr.Messages[0].Content.(*sdk.TextContent).Text != ins {
		t.Error("prompt text should equal instructions")
	}
	rs, err := h.cs.ListResources(context.Background(), nil)
	if err != nil || len(rs.Resources) != 2 {
		t.Fatalf("resources: %v %v", rs, err)
	}
	conv := ""
	for _, r := range rs.Resources {
		if strings.HasPrefix(r.URI, "file://") {
			conv = r.URI
		} else if r.URI != askViewURI {
			t.Errorf("unexpected resource %s", r.URI)
		}
	}
	rr, err := h.cs.ReadResource(context.Background(), &sdk.ReadResourceParams{URI: conv})
	if err != nil || rr.Contents[0].Text != h.file(store.ConventionsFile) {
		t.Errorf("resource read: %v", err)
	}
	tools, _ := h.cs.ListTools(context.Background(), nil)
	names := map[string]*sdk.Tool{}
	for _, tl := range tools.Tools {
		names[tl.Name] = tl
	}
	want := []string{"workspace_status", "desire_add", "desire_edit", "desire_adopt", "desire_retire", "desire_show", "desire_list", "intention_add", "intention_edit", "intention_firm", "intention_retire", "intention_show", "intention_list", "availability_add", "availability_renew", "availability_supersede", "availability_retire", "availability_list", "commitment_import", "commitment_adopt", "commitment_accept", "commitment_decline", "commitment_cancel", "commitment_show", "commitment_list", "occurrences", "generate", "resolve", "select", "unresolved", "check", "acknowledge", "bounds", "validate", "migrate", "terminus_ask"}
	if len(names) != len(want) {
		t.Errorf("%d tools, want %d", len(names), len(want))
	}
	for _, n := range want {
		if names[n] == nil {
			t.Errorf("missing tool %s", n)
		}
	}
	if !names["check"].Annotations.ReadOnlyHint || names["intention_add"].Annotations.DestructiveHint == nil || *names["intention_add"].Annotations.DestructiveHint {
		t.Error("annotations")
	}
	// The window schema is typed, not a string.
	var schema map[string]any
	b, _ := json.Marshal(names["intention_add"].InputSchema)
	_ = json.Unmarshal(b, &schema)
	props := schema["properties"].(map[string]any)
	if props["window"].(map[string]any)["properties"] == nil || props["serves"].(map[string]any)["items"] == nil {
		t.Errorf("input schema: %v", props["window"])
	}
	// Every tool declares as required exactly the parameters its verb refuses
	// to run without, as the specification's Reference Tool Set marks them
	// (issue #4). Add tools carry them although their inputs are embedded in
	// edit and supersede, where every field is optional.
	required := map[string][]string{
		"desire_add": {"title"}, "desire_edit": {"id"}, "desire_adopt": {"id"}, "desire_retire": {"id", "kind"}, "desire_show": {"id"},
		"intention_add": {"title"}, "intention_edit": {"id"}, "intention_firm": {"id"}, "intention_retire": {"id", "kind"}, "intention_show": {"id"},
		"availability_add": {"subject", "capacity", "window"}, "availability_renew": {"id", "valid_until"}, "availability_supersede": {"id"}, "availability_retire": {"id", "kind"},
		"commitment_import": {"event"}, "commitment_adopt": {"id", "intention"},
		"commitment_accept": {"id"}, "commitment_decline": {"id"}, "commitment_cancel": {"id"}, "commitment_show": {"id"},
		"resolve": {"id"}, "select": {"id"}, "acknowledge": {"id", "kind"}, "terminus_ask": {"id"},
	}
	for _, n := range want {
		b, _ := json.Marshal(names[n].InputSchema)
		var sc struct {
			Required   []string       `json:"required"`
			Properties map[string]any `json:"properties"`
		}
		_ = json.Unmarshal(b, &sc)
		sort.Strings(sc.Required)
		exp := append([]string(nil), required[n]...)
		sort.Strings(exp)
		if strings.Join(sc.Required, ",") != strings.Join(exp, ",") {
			t.Errorf("%s required = %v, want %v", n, sc.Required, exp)
		}
		for _, f := range exp {
			if sc.Properties[f] == nil {
				t.Errorf("%s requires %s but does not declare it", n, f)
			}
		}
	}
}

func TestIntentionLifecycle(t *testing.T) {
	h := newHarness(t, "claude-ai", Options{})
	a := h.ok("intention_add", map[string]any{"title": "Draft the budget narrative", "duration": "PT90M", "window": map[string]any{"calendar": "2026-W38", "clock": "09:00/12:00"}, "activity": "deep-work"})
	id := str(a, "id")
	if a["created"] != true || !strings.HasPrefix(id, "int_") || obj(a)["stability"] != "tentative" || str(obj(a), "subject") != ada {
		t.Fatalf("add: %v", a)
	}
	src := obj(a)["source"].(map[string]any)
	if src["author"] != ada || src["harness"] != "claude-ai" {
		t.Errorf("attribution: %v", src)
	}
	body := h.file("intentions/" + id + ".yaml")
	if !strings.Contains(body, "timestamp: "+rnow) || !strings.Contains(body, "calendar: 2026-W38") {
		t.Errorf("file:\n%s", body)
	}
	// Ranged duration as an object; window anchors merge; clear removes.
	e := h.ok("intention_edit", map[string]any{"id": id, "duration": map[string]any{"nominal": "PT90M", "min": "PT1H", "max": "PT2H"}, "window": map[string]any{"clock": "10:00/12:00"}, "clear": []string{"activity"}})
	o := obj(e)
	if o["duration"].(map[string]any)["min"] != "PT1H" || o["window"].(map[string]any)["clock"] != "10:00/12:00" || o["window"].(map[string]any)["calendar"] != "2026-W38" || o["activity"] != nil || e["projection_changed"] != true {
		t.Errorf("edit: %v", o)
	}
	// Prose only: version unchanged.
	e2 := h.ok("intention_edit", map[string]any{"id": id, "description": "More words"})
	if e2["projection_changed"] != false || str(e2, "version") != str(e, "version") {
		t.Errorf("prose edit changed version: %v", e2)
	}
	// Show and list.
	s := h.ok("intention_show", map[string]any{"id": id})
	if str(s, "id") != id || s["flags"] == nil {
		t.Errorf("show: %v", s)
	}
	l := h.ok("intention_list", map[string]any{"subject": ada})
	if int(l["count"].(float64)) != 1 {
		t.Errorf("list: %v", l)
	}
	// The data rides in the text too, for clients that show the model only text.
	res, err := h.cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "intention_list", Arguments: map[string]any{"subject": ada}})
	if err != nil || len(res.Content) != 2 {
		t.Fatalf("list content: %v %v", err, res)
	}
	var fromText map[string]any
	if err := json.Unmarshal([]byte(res.Content[1].(*sdk.TextContent).Text), &fromText); err != nil || res.Content[0].(*sdk.TextContent).Text != "1 intentions" || str(fromText["intentions"].([]any)[0].(map[string]any), "id") != id {
		t.Errorf("list text: %v %v", err, res.Content)
	}
	// Harness firm without policy refused; with policy firms and records firmed_under.
	h.fail("intention_firm", map[string]any{"id": id}, "refused")
	term := h.ok("intention_add", map[string]any{"title": "Ship the budget", "auto_firm": "max_duration=PT2H"})
	h.ok("intention_edit", map[string]any{"id": id, "serves": []map[string]any{{"id": str(term, "id"), "role": "for-the-sake-of"}}})
	// A drafted policy authorises nothing until the person firms it.
	if msg := h.fail("intention_firm", map[string]any{"id": id, "policy": str(term, "id")}, "refused"); !strings.Contains(msg, "draft") {
		t.Errorf("draft policy: %s", msg)
	}
	h.firm(str(term, "id"))
	f := h.ok("intention_firm", map[string]any{"id": id, "policy": str(term, "id")})
	if obj(f)["stability"] != "firm" || obj(f)["firmed_under"] != str(term, "id") {
		t.Errorf("firm: %v", obj(f))
	}
	// Retire, then edits refuse; list retired.
	r := h.ok("intention_retire", map[string]any{"id": id, "kind": "fulfilled", "reason": "done"})
	if obj(r)["retired"].(map[string]any)["kind"] != "fulfilled" {
		t.Errorf("retire: %v", r)
	}
	h.fail("intention_edit", map[string]any{"id": id, "title": "x"}, "refused")
	if l := h.ok("intention_list", map[string]any{"retired": true}); int(l["count"].(float64)) != 1 {
		t.Errorf("retired list: %v", l)
	}
	// Errors carry the CLI's codes.
	h.fail("intention_show", map[string]any{"id": "int_0000"}, "not_found")
	h.rejected("intention_add", map[string]any{}, "title")
	h.fail("intention_add", map[string]any{"title": "bad", "duration": "90 minutes"}, "invalid")
	h.fail("intention_retire", map[string]any{"id": str(term, "id"), "kind": "superseded"}, "refused")
}

func TestAvailabilityLifecycle(t *testing.T) {
	h := newHarness(t, "claude-ai", Options{})
	h.rejected("availability_add", map[string]any{"capacity": "PT3H", "window": map[string]any{"clock": "09:00/12:00"}}, "subject")
	a := h.ok("availability_add", map[string]any{"subject": ada, "title": "Tuesday mornings", "capacity": "PT3H", "window": map[string]any{"calendar": "2026-09/2026-12", "clock": "09:00/12:00"}, "activities": []string{"deep-work"}, "cadence": "FREQ=WEEKLY;BYDAY=TU"})
	id := str(a, "id")
	if !strings.HasPrefix(id, "avl_") || a["effective_valid_until_from"] != "default_horizon" || obj(a)["scope"] != "personal" {
		t.Fatalf("add: %v", a)
	}
	rn := h.ok("availability_renew", map[string]any{"id": id, "valid_until": "2027-06"})
	if rn["effective_valid_until_from"] != "explicit" {
		t.Errorf("renew: %v", rn)
	}
	h.fail("availability_renew", map[string]any{"id": id, "valid_until": "2026-10"}, "refused")
	sp := h.ok("availability_supersede", map[string]any{"id": id, "capacity": "PT2H", "reason": "less time"})
	nid := str(sp, "id")
	if nid == id || obj(sp)["duration"] != "PT2H" || sp["superseded"].(map[string]any)["id"] != id || obj(sp)["window"].(map[string]any)["clock"] != "09:00/12:00" {
		t.Errorf("supersede: %v", sp)
	}
	if !strings.Contains(h.file("availability/"+id+".yaml"), "superseded_by: "+nid) {
		t.Error("old availability not retired as superseded")
	}
	// Scope only widens.
	wide := h.ok("availability_supersede", map[string]any{"id": nid, "scope": "organisation"})
	nid = str(wide, "id")
	h.fail("availability_supersede", map[string]any{"id": nid, "scope": "personal"}, "refused")
	l := h.ok("availability_list", map[string]any{"subject": ada})
	if int(l["count"].(float64)) != 1 || str(list(l, "availability")[0].(map[string]any), "id") != nid {
		t.Errorf("list: %v", l)
	}
	rt := h.ok("availability_retire", map[string]any{"id": nid, "kind": "retracted"})
	if obj(rt)["retired"].(map[string]any)["kind"] != "retracted" {
		t.Errorf("retire: %v", rt)
	}
}

func TestResolutionLoop(t *testing.T) {
	h := newHarness(t, "claude-ai", Options{})
	av := func(args map[string]any) map[string]any {
		args["subject"], args["window"].(map[string]any)["calendar"] = ada, "2026-09/2026-12"
		return h.ok("availability_add", args)
	}
	av(map[string]any{"title": "Tuesday mornings", "capacity": "PT3H", "window": map[string]any{"clock": "09:00/12:00"}, "activities": []string{"deep-work"}, "cadence": "FREQ=WEEKLY;BYDAY=TU"})
	av(map[string]any{"title": "Weekday afternoons", "capacity": "PT4H", "window": map[string]any{"clock": "13:00/17:00"}, "activities": []string{"meeting"}, "cadence": "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"})
	h.ok("availability_add", map[string]any{"subject": room, "capacity": "PT8H", "window": map[string]any{"calendar": "2026-09/2026-12", "clock": "08:00/18:00"}, "cadence": "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"})

	a := h.ok("intention_add", map[string]any{"title": "Draft the budget narrative", "duration": "PT90M", "window": map[string]any{"calendar": "2026-W38"}, "activity": "deep-work"})
	r := h.ok("resolve", map[string]any{"id": str(a, "id"), "limit": 4})
	cands := list(r, "candidates")
	if len(cands) != 4 || int(r["candidates_considered"].(float64)) != 7 || cands[0].(map[string]any)["start"] != "2026-09-15T09:00:00+10:00" || cands[0].(map[string]any)["rank"].(float64) != 1 {
		t.Fatalf("resolve: %v", r)
	}
	if fi, _ := os.ReadDir(filepath.Join(h.ws.Root, "resolutions")); len(fi) != 0 {
		t.Error("resolve wrote a record")
	}
	h.fail("select", map[string]any{"id": str(a, "id")}, "usage")
	s := h.ok("select", map[string]any{"id": str(a, "id"), "candidate": 1})
	rec := s["resolution"].(map[string]any)
	if rec["selector"] != "person" || rec["intention"] != str(a, "id") || s["intention"].(map[string]any)["placement"].(map[string]any)["start"] != "2026-09-15T09:00:00+10:00[Australia/Melbourne]" {
		t.Errorf("select: %v", s)
	}
	h.fail("select", map[string]any{"id": str(a, "id"), "candidate": 2}, "refused")
	// A harness under a policy: terminus with auto_select covering a short intention.
	term := h.ok("intention_add", map[string]any{"title": "Keep the board informed", "auto_select": "max_duration=PT1H"})
	b := h.ok("intention_add", map[string]any{"title": "Read the board pack", "duration": "PT1H", "window": map[string]any{"calendar": "2026-W38"}, "activity": "deep-work", "serves": []map[string]any{{"id": str(term, "id"), "role": "for-the-sake-of"}}})
	h.fail("select", map[string]any{"id": str(b, "id"), "policy": str(a, "id")}, "refused")
	h.fail("select", map[string]any{"id": str(b, "id"), "policy": str(term, "id")}, "refused")
	h.firm(str(term, "id"))
	sb := h.ok("select", map[string]any{"id": str(b, "id"), "policy": str(term, "id")})
	if sb["resolution"].(map[string]any)["selector"] != str(term, "id") || sb["policy"] != str(term, "id") || sb["candidate"].(map[string]any)["start"] != "2026-09-15T10:30:00+10:00" {
		t.Errorf("policy select: %v", sb)
	}
	// Parties: a commitment with everyone tentative.
	m := h.ok("intention_add", map[string]any{"title": "Review in room 3", "duration": "PT1H", "window": map[string]any{"calendar": "2026-W38"}, "activity": "meeting", "parties": []string{room}})
	sm := h.ok("select", map[string]any{"id": str(m, "id"), "candidate": 1})
	cmt, _ := sm["commitment"].(map[string]any)
	if cmt == nil || len(list(cmt, "parties")) != 2 || cmt["intention"] != str(m, "id") {
		t.Errorf("commitment: %v", sm)
	}
	// Displacement is reported; check and acknowledge round-trip.
	d := h.ok("intention_add", map[string]any{"title": "Two hours", "duration": "PT2H", "window": map[string]any{"calendar": "2026-09-14", "clock": "13:00/15:00"}, "activity": "meeting"})
	rd := h.ok("resolve", map[string]any{"id": str(d, "id")})
	if c0 := list(rd, "candidates")[0].(map[string]any); c0["rank"].(float64) != 2 || len(list(c0, "displaces")) != 1 {
		t.Errorf("displacement: %v", rd)
	}
	sd := h.ok("select", map[string]any{"id": str(d, "id"), "candidate": 1})
	var own map[string]any
	for _, f := range list(sd, "flags") {
		if f := f.(map[string]any); f["subject"] == str(d, "id") && f["kind"] == "window-clash" {
			own = f
		}
	}
	if own == nil {
		t.Fatalf("flags after displacing select: %v", sd)
	}
	ck := h.ok("check", map[string]any{"ids": []string{str(d, "id")}})
	if int(ck["count"].(float64)) == 0 {
		t.Errorf("check: %v", ck)
	}
	cp := str(own, "counterpart")
	ak := h.ok("acknowledge", map[string]any{"id": str(d, "id"), "kind": "window-clash", "counterpart": cp, "reason": "the review can move"})
	if ak["acknowledgement"].(map[string]any)["counterpart_version"] == "" || len(list(ak, "flags")) != 0 {
		t.Errorf("acknowledge: %v", ak)
	}
	h.fail("acknowledge", map[string]any{"id": str(d, "id"), "kind": "nonsense"}, "usage")
	// Generation, bounds, validate, status.
	rec2 := h.ok("intention_add", map[string]any{"title": "Weekly review", "duration": "PT1H", "window": map[string]any{"calendar": "2026-09/2026-12"}, "cadence": "FREQ=WEEKLY;BYDAY=FR"})
	g := h.ok("generate", map[string]any{"horizon": "P3W", "recurring": []string{str(rec2, "id")}})
	if int(g["count"].(float64)) != 3 {
		t.Errorf("generate: %v", g)
	}
	if g2 := h.ok("generate", map[string]any{"horizon": "P3W"}); int(g2["count"].(float64)) != 0 || len(list(g2, "skipped")) != 3 {
		t.Errorf("generate idempotent: %v", g2)
	}
	h.ok("intention_add", map[string]any{"title": "Pending", "duration": "PT1H", "window": map[string]any{"calendar": "2026-W38"}, "activity": "meeting"})
	un := h.ok("unresolved", map[string]any{})
	if int(un["count"].(float64)) != 4 || un["counts"].(map[string]any)["ready"].(float64) != 1 || un["counts"].(map[string]any)["no_candidates"].(float64) != 3 {
		t.Errorf("unresolved: %v", un["counts"])
	}
	if un := h.ok("unresolved", map[string]any{"subject": room}); int(un["count"].(float64)) != 0 {
		t.Errorf("unresolved subject filter: %v", un)
	}
	// An untracked party constrains no supply, and the record says whose
	// time the placement assumes.
	ext := "mailto:someone@another-company.example"
	x := h.ok("intention_add", map[string]any{"title": "Call the supplier", "duration": "PT1H", "window": map[string]any{"calendar": "2026-W38"}, "activity": "meeting", "parties": []string{ext}})
	rx := h.ok("resolve", map[string]any{"id": str(x, "id")})
	if len(list(rx, "candidates")) == 0 || rx["no_supply"] != nil {
		t.Fatalf("untracked party over MCP: %v", rx)
	}
	if p := list(rx, "presumed"); len(p) != 1 || p[0] != ext {
		t.Errorf("presumed over MCP: %v", rx["presumed"])
	}
	sx := h.ok("select", map[string]any{"id": str(x, "id"), "candidate": 1})
	if p, _ := sx["resolution"].(map[string]any)["presumed"].([]any); len(p) != 1 || p[0] != ext {
		t.Errorf("record presumed over MCP: %v", sx["resolution"])
	}
	bd := h.ok("bounds", map[string]any{"calendar": "2026-W38", "clock": "09:00/12:00"})
	if int(bd["count"].(float64)) != 7 || bd["timezone"] != "Australia/Melbourne" {
		t.Errorf("bounds: %v", bd)
	}
	h.fail("bounds", map[string]any{}, "usage")
	v := h.ok("validate", map[string]any{})
	if v["ok"] != true {
		t.Errorf("validate: %v", v)
	}
	ws := h.ok("workspace_status", map[string]any{})
	if str(ws, "root") != h.ws.Root || ws["counts"].(map[string]any)["intention"].(float64) < 8 || ws["counts"].(map[string]any)["resolution"].(float64) != 5 {
		t.Errorf("status: %v", ws)
	}
}

func TestAttributionPrecedence(t *testing.T) {
	// Server flags beat env and workspace; a placeholder counts as absent;
	// the client name is the harness of last resort.
	h := newHarness(t, "Claude Desktop", Options{Author: "${user_config.author}", Model: "claude-fable-5-1"})
	t.Setenv(EnvHarness, "env-harness")
	a := h.ok("intention_add", map[string]any{"title": "A"})
	src := obj(a)["source"].(map[string]any)
	if src["author"] != ada || src["harness"] != "env-harness" || src["model"] != "claude-fable-5-1" {
		t.Errorf("precedence: %v", src)
	}
	t.Setenv(EnvHarness, "")
	b := h.ok("intention_add", map[string]any{"title": "B", "source": map[string]any{"author": "https://example.com/people/bob"}})
	src = obj(b)["source"].(map[string]any)
	if src["author"] != "https://example.com/people/bob" || src["harness"] != "Claude Desktop" {
		t.Errorf("call and client: %v", src)
	}
}

func TestConcurrentWrites(t *testing.T) {
	h := newHarness(t, "claude-ai", Options{})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			h.ok("intention_add", map[string]any{"title": "Parallel " + string(rune('a'+i))})
		}(i)
	}
	wg.Wait()
	if l := h.ok("intention_list", map[string]any{}); int(l["count"].(float64)) != 8 {
		t.Errorf("after concurrent adds: %v", l["count"])
	}
	if v := h.ok("validate", map[string]any{}); v["ok"] != true {
		t.Errorf("validate: %v", v)
	}
}

func TestCommitmentTools(t *testing.T) {
	h := newHarness(t, "claude-ai", Options{})
	h.ok("availability_add", map[string]any{"subject": ada, "capacity": "PT4H", "window": map[string]any{"calendar": "2026-09/2026-12", "clock": "13:00/17:00"}, "activities": []string{"meeting"}, "cadence": "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"})
	h.ok("availability_add", map[string]any{"subject": room, "capacity": "PT8H", "window": map[string]any{"calendar": "2026-09/2026-12", "clock": "08:00/18:00"}, "cadence": "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"})
	in := h.ok("intention_add", map[string]any{"title": "Review in room 3", "duration": "PT1H", "window": map[string]any{"calendar": "2026-W38"}, "activity": "meeting", "parties": []string{room}})
	sel := h.ok("select", map[string]any{"id": str(in, "id"), "candidate": 1})
	cmt := sel["commitment"].(map[string]any)["id"].(string)

	a := h.ok("commitment_accept", map[string]any{"id": cmt})
	if a["party"] != ada || a["status"] != "accepted" || a["previous_version"] == a["version"] {
		t.Fatalf("accept: %v", a)
	}
	if a["source"].(map[string]any)["harness"] != "claude-ai" {
		t.Errorf("the relaying harness is recorded: %v", a["source"])
	}
	h.fail("commitment_accept", map[string]any{"id": cmt}, "refused")
	h.fail("commitment_decline", map[string]any{"id": cmt, "party": "https://example.com/people/bob"}, "refused")
	h.ok("commitment_decline", map[string]any{"id": cmt})

	sh := h.ok("commitment_show", map[string]any{"id": cmt})
	if sh["intention_resolved"].(map[string]any)["id"] != str(in, "id") || sh["flags"] == nil {
		t.Errorf("show: %v", sh)
	}
	if l := h.ok("commitment_list", map[string]any{"status": "tentative", "party": room}); int(l["count"].(float64)) != 1 {
		t.Errorf("list: %v", l)
	}
	h.fail("commitment_list", map[string]any{"status": "maybe"}, "usage")

	// Cancelling frees the intention, which returns to unresolved.
	c := h.ok("commitment_cancel", map[string]any{"id": cmt, "reason": "the room fell through"})
	if c["freed"].(map[string]any)["id"] != str(in, "id") || obj(c)["retired"].(map[string]any)["kind"] != "cancelled" {
		t.Fatalf("cancel: %v", c)
	}
	if obj(c["freed"].(map[string]any))["placement"] != nil {
		t.Error("freed intention still placed")
	}
	found := false
	for _, e := range list(h.ok("unresolved", map[string]any{}), "entries") {
		if e.(map[string]any)["id"] == str(in, "id") {
			found = true
		}
	}
	if !found {
		t.Error("freed intention absent from unresolved")
	}
	h.fail("commitment_cancel", map[string]any{"id": cmt}, "refused")
	h.fail("commitment_show", map[string]any{"id": str(in, "id")}, "usage")
	if l := h.ok("commitment_list", map[string]any{"cancelled": true}); int(l["count"].(float64)) != 1 {
		t.Errorf("cancelled list: %v", l)
	}
}

func TestEveryIntentionReachesATerminus(t *testing.T) {
	h := newHarness(t, "claude-ai", Options{})
	// Unserved write accepted with the finding; a drafted terminus reported as a draft.
	a := h.ok("intention_add", map[string]any{"title": "A", "duration": "PT1H", "window": map[string]any{"calendar": "2026-W40"}})
	fs, _ := a["findings"].([]any)
	if len(fs) != 1 || fs[0].(map[string]any)["code"] != "unserved" || fs[0].(map[string]any)["id"] != str(a, "id") {
		t.Errorf("unserved add: %v", a)
	}
	d := h.ok("intention_add", map[string]any{"title": "being someone who follows through"})
	if fs, _ := d["findings"].([]any); len(fs) != 1 || fs[0].(map[string]any)["code"] != "draft_terminus" {
		t.Errorf("draft: %v", d)
	}
	// Every call through this server carries the client as harness, so a
	// terminus is never firmed here, policy or not; the person firms it in the CLI.
	p := h.ok("intention_add", map[string]any{"title": "Small things may be firmed", "auto_firm": "max_duration=PT30M"})
	h.fail("intention_firm", map[string]any{"id": str(d, "id")}, "refused")
	h.fail("intention_firm", map[string]any{"id": str(d, "id"), "policy": str(p, "id")}, "refused")
	h.fail("intention_firm", map[string]any{"id": str(d, "id"), "source": map[string]any{"author": ada}}, "refused")
	if strings.Contains(h.file("intentions/"+str(d, "id")+".yaml"), "stability: firm") {
		t.Error("terminus firmed through the server")
	}
	// A served write carries no findings.
	e := h.ok("intention_edit", map[string]any{"id": str(a, "id"), "serves": []map[string]any{{"id": str(p, "id"), "role": "for-the-sake-of"}}})
	if _, has := e["findings"]; !has {
		t.Errorf("serving a draft should still warn: %v", e)
	}
	v := h.ok("validate", map[string]any{})
	if int(v["counts"].(map[string]any)["warning"].(float64)) < 1 || v["ok"] != true {
		t.Errorf("validate: %v", v)
	}
}

func TestTerminusRetirementOverMCP(t *testing.T) {
	h := newHarness(t, "claude-ai", Options{})
	own := str(h.ok("intention_add", map[string]any{"title": "being someone who reads"}), "id")
	h.fail("intention_retire", map[string]any{"id": own, "kind": "fulfilled"}, "refused")
	firm := str(h.ok("intention_add", map[string]any{"title": "being someone who follows through"}), "id")
	h.firm(firm)
	if msg := h.fail("intention_retire", map[string]any{"id": firm, "kind": "abandoned"}, "refused"); !strings.Contains(msg, "person's act") {
		t.Errorf("firm terminus: %s", msg)
	}
	// A draft the person wrote is theirs, even while tentative.
	persons := str(h.ok("intention_add", map[string]any{"title": "being someone who rests"}), "id")
	g, err := h.ws.Load()
	if err != nil {
		t.Fatal(err)
	}
	o, _ := g.Get(persons)
	p := *o.(*model.Intention)
	p.Source = model.Source{Author: ada}
	if err := h.ws.WriteObject(&p); err != nil {
		t.Fatal(err)
	}
	h.fail("intention_retire", map[string]any{"id": persons, "kind": "abandoned"}, "refused")
	for _, id := range []string{firm, persons} {
		if strings.Contains(h.file("intentions/"+id+".yaml"), "retired:") {
			t.Errorf("%s retired through the server", id)
		}
	}
	// Its own draft it may withdraw.
	r := h.ok("intention_retire", map[string]any{"id": own, "kind": "abandoned"})
	if obj(r)["retired"].(map[string]any)["kind"] != "abandoned" {
		t.Errorf("own draft: %v", r)
	}
}

func TestHabitOverMCP(t *testing.T) {
	harnessFormat = model.Format02
	h := newHarness(t, "claude-ai", Options{})
	harnessFormat = model.Format01
	term := str(h.ok("intention_add", map[string]any{"title": "being someone who writes"}), "id")
	h.firm(term)
	rec := str(h.ok("intention_add", map[string]any{"title": "Pages", "duration": "PT1H", "window": map[string]any{"calendar": "2026-09/2026-12"}, "cadence": "FREQ=WEEKLY;BYDAY=TU",
		"serves": []map[string]any{{"id": term, "role": "for-the-sake-of"}}}), "id")
	if msg := h.fail("intention_edit", map[string]any{"id": rec, "habit": true}, "refused"); !strings.Contains(msg, "person's act") {
		t.Errorf("client habituates: %s", msg)
	}
	h.fail("intention_add", map[string]any{"title": "More pages", "duration": "PT1H", "window": map[string]any{"calendar": "2026-09/2026-12"}, "cadence": "FREQ=WEEKLY;BYDAY=WE", "habit": true,
		"serves": []map[string]any{{"id": term, "role": "for-the-sake-of"}}}, "refused")
	if strings.Contains(h.file("intentions/"+rec+".yaml"), "habit") {
		t.Fatal("habit set through the server")
	}
	h.ok("generate", map[string]any{"horizon": "P2W"})
	// The person habituates in the CLI; here, on disk.
	g, err := h.ws.Load()
	if err != nil {
		t.Fatal(err)
	}
	o, _ := g.Get(rec)
	hab := *o.(*model.Intention)
	hab.Habit, hab.Source = true, model.Source{Author: ada}
	if err := h.ws.WriteObject(&hab); err != nil {
		t.Fatal(err)
	}
	if u := h.ok("unresolved", map[string]any{}); len(list(u, "entries")) != 0 {
		t.Errorf("unresolved lists a habit's instances: %v", u)
	}
	// The client may bring the plan back.
	r := h.ok("intention_edit", map[string]any{"id": rec, "habit": false})
	if _, has := obj(r)["habit"]; has || strings.Contains(h.file("intentions/"+rec+".yaml"), "habit") || str(r, "previous_version") == str(r, "version") {
		t.Errorf("client reverts: %v", r)
	}
	if u := h.ok("unresolved", map[string]any{}); len(list(u, "entries")) == 0 {
		t.Errorf("instances should be back after revert: %v", u)
	}
}

func TestDesiresOverMCP(t *testing.T) {
	h := newHarness(t, "claude-ai", Options{})
	d := h.ok("desire_add", map[string]any{"title": "call the accountant", "activity": "admin"})
	if d["created"] != true || !strings.HasPrefix(str(d, "id"), "des_") {
		t.Fatalf("add: %v", d)
	}
	h.rejected("desire_add", map[string]any{}, "title")
	if msg := h.fail("desire_adopt", map[string]any{"id": str(d, "id")}, "refused"); !strings.Contains(msg, "a why") {
		t.Errorf("bare adopt: %s", msg)
	}
	h.fail("desire_retire", map[string]any{"id": str(d, "id"), "kind": "adopted"}, "refused")
	a := h.ok("desire_adopt", map[string]any{"id": str(d, "id"), "duration": "PT30M", "window": map[string]any{"calendar": "2026-W40"}})
	in := a["intention"].(map[string]any)
	if !strings.HasPrefix(str(in, "id"), "int_") || obj(in)["stability"] != "tentative" || obj(in)["activity"] != "admin" {
		t.Errorf("adopted: %v", in)
	}
	if !strings.Contains(h.file("desires/"+str(d, "id")+".yaml"), "adopted_as: "+str(in, "id")) {
		t.Error("desire not retired as adopted")
	}
	if fs, _ := a["findings"].([]any); len(fs) != 1 || fs[0].(map[string]any)["code"] != "unserved" {
		t.Errorf("adoption findings: %v", a["findings"])
	}
	h.fail("desire_adopt", map[string]any{"id": str(d, "id"), "duration": "PT30M"}, "refused")
	e := h.ok("desire_add", map[string]any{"title": "learn the cello"})
	h.ok("desire_retire", map[string]any{"id": str(e, "id"), "kind": "abandoned"})
	l := h.ok("desire_list", map[string]any{})
	lr := h.ok("desire_list", map[string]any{"retired": true})
	if int(l["count"].(float64)) != 0 || int(lr["count"].(float64)) != 2 {
		t.Errorf("list: %v %v", l["count"], lr["count"])
	}
	u := h.ok("unresolved", map[string]any{})
	if int(u["count"].(float64)) != 1 {
		t.Errorf("unresolved should hold only the adopted intention: %v", u)
	}
}

func TestMigrateAndZeroTwoOverMCP(t *testing.T) {
	h := newHarness(t, "claude-ai", Options{})
	p := h.ok("migrate", map[string]any{"check": true})
	if p["format_before"] != "intentions/0.1" || p["applied"] != false {
		t.Errorf("migrate check: %v", p)
	}
	if !strings.Contains(h.file("intentions.yaml"), "intentions/0.1") {
		t.Error("check wrote")
	}
	m := h.ok("migrate", map[string]any{})
	if m["applied"] != true || !strings.Contains(h.file("intentions.yaml"), "intentions/0.3") {
		t.Errorf("migrate: %v", m)
	}
	// Under 0.2 an unserved write is refused and the availability keys are the new ones.
	h.fail("intention_add", map[string]any{"title": "Bare", "duration": "PT1H", "window": map[string]any{"calendar": "2026-W40"}}, "refused")
	a := h.ok("availability_add", map[string]any{"subject": ada, "capacity": "PT2H", "window": map[string]any{"calendar": "2026-W40"}, "activities": []string{"deep-work"}})
	if !strings.Contains(h.file(str(a, "path")), "capacity: PT2H") {
		t.Error("availability not written under 0.2")
	}
	h.rejected("availability_add", map[string]any{"subject": ada, "window": map[string]any{"calendar": "2026-W41"}}, "capacity")
	if l := h.ok("availability_list", map[string]any{"activities": "deep-work"}); int(l["count"].(float64)) != 1 {
		t.Errorf("list by activities: %v", l)
	}
}

func TestCalendarHoldOverMCP(t *testing.T) {
	h := newHarness(t, "claude-ai", Options{})
	h.ok("availability_add", map[string]any{"subject": ada, "capacity": "PT3H", "window": map[string]any{"calendar": "2026-09/2026-12", "clock": "09:00/12:00"}, "cadence": "FREQ=WEEKLY;BYDAY=TU"})
	a := str(h.ok("intention_add", map[string]any{"title": "Draft chapter", "duration": "PT1H", "window": map[string]any{"calendar": "2026-W38"}}), "id")
	h.ok("select", map[string]any{"id": a, "candidate": 1})
	h.firm(a)
	before := h.file("intentions/" + a + ".yaml")

	// The client records the hold it wrote: no policy, version and source unchanged.
	link := map[string]any{"system": "icalendar", "uid": "abc-123@cal.example"}
	r := h.ok("intention_edit", map[string]any{"id": a, "external": link})
	body := h.file("intentions/" + a + ".yaml")
	if str(r, "previous_version") != str(r, "version") || !strings.Contains(body, "uid: abc-123@cal.example") || strings.Contains(body, "harness:") || strings.Contains(before, "harness:") {
		t.Errorf("client records a hold: %v\n%s", r, body)
	}
	if msg := h.fail("intention_edit", map[string]any{"id": a, "parties": []string{room}}, "refused"); !strings.Contains(msg, "clear it in the same write") {
		t.Errorf("gaining parties: %s", msg)
	}

	// The lookup finds the holder after it is retired; clear removes the link.
	h.ok("intention_retire", map[string]any{"id": a, "kind": "fulfilled"})
	if l := h.ok("intention_list", map[string]any{"external": "abc-123@cal.example"}); int(l["count"].(float64)) != 1 {
		t.Errorf("lookup of a retired holder: %v", l)
	}
	if l := h.ok("intention_list", map[string]any{"external": "not-a-hold"}); int(l["count"].(float64)) != 0 {
		t.Errorf("unknown uid: %v", l)
	}
	h.fail("intention_list", map[string]any{"external_system": "icalendar"}, "usage")
	b := str(h.ok("intention_add", map[string]any{"title": "Revise chapter", "duration": "PT1H", "window": map[string]any{"calendar": "2026-W38"}}), "id")
	h.ok("select", map[string]any{"id": b, "candidate": 1})
	if msg := h.fail("intention_edit", map[string]any{"id": b, "parties": []string{room}, "external": map[string]any{"system": "icalendar", "uid": "p"}}, "invalid"); !strings.Contains(msg, "belongs on that commitment") {
		t.Errorf("with parties: %s", msg)
	}
	if msg := h.fail("intention_edit", map[string]any{"id": b, "external": link}, "refused"); !strings.Contains(msg, "already the hold of "+a) {
		t.Errorf("duplicate: %s", msg)
	}
	h.ok("intention_edit", map[string]any{"id": b, "external": map[string]any{"system": "icalendar", "uid": "b"}})
	h.ok("intention_edit", map[string]any{"id": b, "clear": []string{"external"}})
	if strings.Contains(h.file("intentions/"+b+".yaml"), "external") {
		t.Error("clear: [external] left the link")
	}
}

// A client recording a hold link that an imported commitment already carries
// is accepted, and the result names the commitment under findings.
func TestHoldImportedBeforeRecognisedOverMCP(t *testing.T) {
	h := newHarness(t, "claude-ai", Options{})
	h.ok("availability_add", map[string]any{"subject": ada, "capacity": "PT3H", "window": map[string]any{"calendar": "2026-09/2026-12", "clock": "09:00/12:00"}, "cadence": "FREQ=WEEKLY;BYDAY=TU"})
	a := str(h.ok("intention_add", map[string]any{"title": "Draft chapter", "duration": "PT1H", "window": map[string]any{"calendar": "2026-W38"}}), "id")
	h.ok("select", map[string]any{"id": a, "candidate": 1})
	cmt := "cmt_01a06d15-3f8a-7d61-8c2b-9a4e6f1d3b05"
	body := "id: " + cmt + "\nparties:\n  - uri: " + ada + "\n    status: accepted\nplacement:\n  start: 2026-09-15T09:00:00+10:00\n  duration: PT1H\n" +
		"origin: import\nexternal:\n  system: icalendar\n  uid: abc-123@cal.example\ntitle: Imported\nsource:\n  author: " + ada +
		"\ntimestamp: 2026-09-08T14:02:00Z\nacknowledgements: []\n"
	if err := os.WriteFile(filepath.Join(h.ws.Root, "commitments", cmt+".yaml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	r := h.ok("intention_edit", map[string]any{"id": a, "external": map[string]any{"system": "icalendar", "uid": "abc-123@cal.example"}})
	found := false
	for _, f := range list(r, "findings") {
		m := f.(map[string]any)
		found = found || (m["code"] == "hold_imported" && strings.Contains(m["message"].(string), cmt))
	}
	if !found || !strings.Contains(h.file("intentions/"+a+".yaml"), "uid: abc-123@cal.example") {
		t.Errorf("hold_imported over MCP: %v", r)
	}
}

// Import and adopt over MCP give the CLI's results, with the client as harness.
func TestImportAndAdoptOverMCP(t *testing.T) {
	h := newHarness(t, "claude-ai", Options{})
	h.ok("availability_add", map[string]any{"subject": ada, "capacity": "PT6H", "window": map[string]any{"calendar": "2026-09/2026-12", "clock": "18:00/23:00"}})
	in := str(h.ok("intention_add", map[string]any{"title": "See the quartet", "duration": "PT2H", "window": map[string]any{"calendar": "2026-09/2026-12"}}), "id")
	ev := map[string]any{"system": "icalendar", "uid": "ticket-1@venue.example", "start": "2026-09-18T19:00:00+10:00", "duration": "PT2H", "title": "Quartet"}
	r := h.ok("commitment_import", map[string]any{"event": ev})
	cmt := str(r, "id")
	if str(r, "outcome") != "created" || !strings.Contains(h.file("commitments/"+cmt+".yaml"), "harness: claude-ai") {
		t.Errorf("import: %v", r)
	}
	found := false
	for _, f := range list(r, "findings") {
		found = found || f.(map[string]any)["code"] == "directed_at_no_one"
	}
	if !found {
		t.Errorf("import findings: %v", r)
	}
	if again := h.ok("commitment_import", map[string]any{"event": ev}); str(again, "outcome") != "unchanged" {
		t.Errorf("re-import: %v", again)
	}
	h.fail("commitment_import", map[string]any{"event": map[string]any{"system": "icalendar", "uid": "x", "start": "2026-09-18T19:00:00+10:00", "duration": "PT1H", "cn": "Ada"}}, "usage")
	// A zone this binary does not know is dropped and reported; a known one is kept.
	dz := h.ok("commitment_import", map[string]any{"event": map[string]any{"system": "icalendar", "uid": "tz-1", "start": "2026-09-19T19:00:00+10:00", "duration": "PT1H", "time_zone": "AUS Eastern Standard Time"}})
	if d, _ := dz["zone_dropped"].(map[string]any); d == nil || d["time_zone"] != "AUS Eastern Standard Time" || !strings.Contains(h.file("commitments/"+str(dz, "id")+".yaml"), "start: 2026-09-19T19:00:00+10:00\n") {
		t.Errorf("zone_dropped: %v", dz)
	}
	kz := h.ok("commitment_import", map[string]any{"event": map[string]any{"system": "icalendar", "uid": "tz-2", "start": "2026-09-20T19:00:00+10:00", "duration": "PT1H", "time_zone": "Australia/Brisbane"}})
	if kz["zone_dropped"] != nil || !strings.Contains(h.file("commitments/"+str(kz, "id")+".yaml"), "start: 2026-09-20T19:00:00+10:00[Australia/Brisbane]\n") {
		t.Errorf("zone kept: %v", kz)
	}

	a := h.ok("commitment_adopt", map[string]any{"id": cmt, "intention": in})
	rec := a["resolution"].(map[string]any)
	if rec["selector"] != "person" || str(a, "adopted") != cmt || !strings.Contains(h.file("commitments/"+cmt+".yaml"), "intention: "+in) {
		t.Errorf("adopt: %v", a)
	}
	if src, _ := rec["source"].(map[string]any); src["harness"] != "claude-ai" {
		t.Errorf("adopt source: %v", rec["source"])
	}
	b := str(h.ok("intention_add", map[string]any{"title": "Dinner", "duration": "PT2H", "window": map[string]any{"calendar": "2026-09/2026-12"}, "parties": []string{room}}), "id")
	h.fail("commitment_adopt", map[string]any{"id": cmt, "intention": b}, "refused")
}

func TestSplitTerminusOverMCP(t *testing.T) {
	h := newHarness(t, "claude-ai", Options{})
	add := func(args map[string]any) string { return str(h.ok("intention_add", args), "id") }
	own := add(map[string]any{"title": "being someone who looks after their health"})
	u := add(map[string]any{"title": "being someone who is strong in old age"})
	v := add(map[string]any{"title": "being someone with a calm mind"})
	dep := add(map[string]any{"title": "Swim", "duration": "PT1H", "serves": []any{map[string]any{"id": own, "role": "for-the-sake-of"}}})
	sched := add(map[string]any{"title": "Plan", "duration": "PT1H", "serves": []any{map[string]any{"id": u, "role": "for-the-sake-of"}}})

	// An array on anything but a terminus is refused, and on a desire it is a usage error.
	h.fail("intention_retire", map[string]any{"id": sched, "kind": "superseded", "superseded_by": []any{u, v}}, "refused")
	d1 := str(h.ok("desire_add", map[string]any{"title": "a"}), "id")
	d2 := str(h.ok("desire_add", map[string]any{"title": "b"}), "id")
	h.fail("desire_retire", map[string]any{"id": d1, "kind": "superseded", "superseded_by": []any{d2}}, "usage")

	// The client splits its own draft: sorted, mirrored in the result, findings named.
	first, second := u, v
	if second < first {
		first, second = second, first
	}
	r := h.ok("intention_retire", map[string]any{"id": own, "kind": "superseded", "superseded_by": []any{second, first}})
	if !strings.Contains(h.file("intentions/"+own+".yaml"), "  superseded_by:\n    - "+first+"\n    - "+second+"\n") {
		t.Errorf("file:\n%s", h.file("intentions/"+own+".yaml"))
	}
	if got, _ := r["retired"].(map[string]any)["superseded_by"].([]any); len(got) != 2 || got[0] != first {
		t.Errorf("result: %v", r["retired"])
	}
	fs := list(r, "findings")
	if len(fs) != 1 || fs[0].(map[string]any)["code"] != "split_terminus" || fs[0].(map[string]any)["id"] != dep {
		t.Errorf("findings: %v", fs)
	}

	// An array of one is written as an id.
	w := add(map[string]any{"title": "being someone who sings"})
	h.ok("intention_retire", map[string]any{"id": w, "kind": "superseded", "superseded_by": []any{u}})
	if !strings.Contains(h.file("intentions/"+w+".yaml"), "superseded_by: "+u+"\n") {
		t.Errorf("one-element array:\n%s", h.file("intentions/"+w+".yaml"))
	}
}

func TestOccurrencesOverMCP(t *testing.T) {
	harnessFormat = model.Format03
	h := newHarness(t, "claude-ai", Options{})
	harnessFormat = model.Format01
	term := str(h.ok("intention_add", map[string]any{"title": "being someone who writes"}), "id")
	h.firm(term)
	at := "2026-09-14T00:00:00Z"
	h.ok("availability_add", map[string]any{"subject": ada, "capacity": "PT3H", "window": map[string]any{"calendar": "2026-09/2026-12", "clock": "09:00/12:00"}, "cadence": "FREQ=WEEKLY;BYDAY=TU"})
	rec := str(h.ok("intention_add", map[string]any{"title": "Pages", "duration": "PT1H", "window": map[string]any{"calendar": "2026-09-01/2026-12"}, "cadence": "FREQ=WEEKLY;BYDAY=TU",
		"serves": []map[string]any{{"id": term, "role": "for-the-sake-of"}}}), "id")
	files := func() int {
		g, err := h.ws.Load()
		if err != nil {
			t.Fatal(err)
		}
		return len(g.Order)
	}
	n := files()
	o := h.ok("occurrences", map[string]any{"now": at, "from": "2026-09-15", "to": "2026-09-30", "recurring": []string{rec}})
	if len(list(o, "occurrences")) != 3 || len(list(h.ok("unresolved", map[string]any{"now": at}), "entries")) < 4 {
		t.Errorf("occurrences: %v", o)
	}
	h.ok("resolve", map[string]any{"id": rec + "@2026-09-22", "now": at})
	h.ok("intention_show", map[string]any{"id": rec + "@2026-09-22", "now": at})
	h.ok("bounds", map[string]any{"id": rec + "@2026-09-22"})
	h.fail("generate", map[string]any{"now": at}, "refused")
	h.fail("intention_firm", map[string]any{"id": rec + "@2026-09-22"}, "refused")
	h.fail("intention_edit", map[string]any{"id": rec + "@2026-09-23", "title": "x"}, "refused")
	if files() != n {
		t.Fatal("a read or a refusal wrote")
	}
	s := h.ok("select", map[string]any{"id": rec + "@2026-09-22", "candidate": 1, "now": at})
	id := str(s["intention"].(map[string]any), "id")
	if strings.Contains(id, "@") || s["materialised"] != rec+"@2026-09-22" {
		t.Errorf("select: %v", s)
	}
	r := h.ok("intention_retire", map[string]any{"id": rec + "@2026-09-29", "kind": "abandoned"})
	e := h.ok("intention_edit", map[string]any{"id": rec + "@2026-10-06", "window": map[string]any{"calendar": "2026-10-07"}})
	a := h.ok("intention_add", map[string]any{"title": "Type up", "duration": "PT1H", "window": map[string]any{"calendar": "2026-10", "relative": map[string]any{"target": rec + "@2026-10-13", "relation": "FINISHTOSTART"}},
		"serves": []map[string]any{{"id": term, "role": "for-the-sake-of"}}})
	if files() != n+6 { // four instances, a resolution, and the new intention
		t.Errorf("files: %d, was %d", files(), n)
	}
	for _, x := range []map[string]any{r, e, a} {
		if strings.Contains(str(x, "id"), "@") || strings.Contains(h.file(str(x, "path")), "@2026") {
			t.Errorf("an address reached a file: %v", x)
		}
	}
	if v := h.ok("validate", map[string]any{}); v["ok"] != true {
		t.Errorf("validate: %v", v)
	}
}

func TestPruneNeedsItsListOverMCP(t *testing.T) {
	harnessFormat = model.Format02
	h := newHarness(t, "claude-ai", Options{})
	harnessFormat = model.Format01
	term := str(h.ok("intention_add", map[string]any{"title": "being someone who writes"}), "id")
	h.firm(term)
	h.ok("intention_add", map[string]any{"title": "Pages", "duration": "PT1H", "window": map[string]any{"calendar": "2026-09-01/2026-12"}, "cadence": "FREQ=WEEKLY;BYDAY=TU",
		"serves": []map[string]any{{"id": term, "role": "for-the-sake-of"}}})
	h.ok("generate", map[string]any{"now": "2026-09-14T00:00:00Z"})
	h.fail("migrate", map[string]any{"prune": true}, "refused")
	if !strings.Contains(h.file("intentions.yaml"), model.Format02) {
		t.Fatal("a refused prune migrated")
	}
	c := h.ok("migrate", map[string]any{"prune": true, "check": true})
	m := h.ok("migrate", map[string]any{"prune": true})
	if len(list(c, "pruned")) < 4 || len(list(m, "pruned")) != len(list(c, "pruned")) || m["applied"] != true {
		t.Errorf("prune: %v", m)
	}
}
