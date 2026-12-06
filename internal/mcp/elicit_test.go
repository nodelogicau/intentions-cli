package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/intentions-cli/internal/model"
)

const grace = "https://example.com/people/grace"

// asker is a client's user, scripted: each elicitation is recorded and
// answered by answer.
type asker struct {
	mu     sync.Mutex
	asked  []*sdk.ElicitParams
	answer func(*sdk.ElicitParams) (*sdk.ElicitResult, error)
}

func (a *asker) handler(ctx context.Context, req *sdk.ElicitRequest) (*sdk.ElicitResult, error) {
	a.mu.Lock()
	a.asked = append(a.asked, req.Params)
	a.mu.Unlock()
	return a.answer(req.Params)
}

func (a *asker) count() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.asked)
}

func answering(action string, content map[string]any) *asker {
	return &asker{answer: func(*sdk.ElicitParams) (*sdk.ElicitResult, error) {
		return &sdk.ElicitResult{Action: action, Content: content}, nil
	}}
}

func elicitHarness(t *testing.T, opts Options, a *asker, author string) *harness {
	t.Helper()
	return newHarnessWith(t, "claude-ai", opts, &sdk.ClientOptions{ElicitationHandler: a.handler}, author)
}

func draftTerminus(h *harness) string {
	h.t.Helper()
	return str(h.ok("intention_add", map[string]any{"title": "being someone who follows through", "description": "Finishing what I start.", "source": map[string]any{"author": ada}}), "id")
}

func (h *harness) unchanged(id, before string) {
	h.t.Helper()
	if after := h.file("intentions/" + id + ".yaml"); after != before {
		h.t.Errorf("%s changed:\n%s", id, after)
	}
}

func TestPersonConfirmsTerminusFirm(t *testing.T) {
	a := answering("accept", map[string]any{"firm": true})
	h := elicitHarness(t, Options{Author: grace}, a, ada)
	id := draftTerminus(h)
	r := h.ok("intention_firm", map[string]any{"id": id})
	if a.count() != 1 {
		t.Fatalf("asked %d times", a.count())
	}
	p := a.asked[0]
	for _, want := range []string{"being someone who follows through", "Finishing what I start.", ada, id} {
		if !strings.Contains(p.Message, want) {
			t.Errorf("message lacks %q: %s", want, p.Message)
		}
	}
	if r["confirmed_by"] != "elicitation" || obj(r)["stability"] != "firm" {
		t.Errorf("result: %v", r)
	}
	src, _ := r["source"].(map[string]any)
	if src["author"] != grace || src["harness"] != nil || src["model"] != nil {
		t.Errorf("result source: %v", src)
	}
	f := h.file("intentions/" + id + ".yaml")
	if !strings.Contains(f, "stability: firm") || !strings.Contains(f, "author: "+grace) {
		t.Errorf("file:\n%s", f)
	}
	for _, no := range []string{"harness:", "model:", "firmed_under:"} {
		if strings.Contains(f, no) {
			t.Errorf("file carries %s:\n%s", no, f)
		}
	}
	v := h.ok("validate", map[string]any{})
	if v["ok"] != true || strings.Contains(stringify(v), id) {
		t.Errorf("validate reports on the firmed terminus: %v", v)
	}
	// Firm now: asking again is refused before any question.
	h.fail("intention_firm", map[string]any{"id": id}, "refused")
	if a.count() != 1 {
		t.Errorf("asked about a firm terminus")
	}
}

func TestPersonDoesNotConfirm(t *testing.T) {
	for name, a := range map[string]*asker{
		"decline":    answering("decline", nil),
		"cancel":     answering("cancel", nil),
		"firm false": answering("accept", map[string]any{"firm": false}),
	} {
		t.Run(name, func(t *testing.T) {
			h := elicitHarness(t, Options{}, a, ada)
			id := draftTerminus(h)
			before := h.file("intentions/" + id + ".yaml")
			if msg := h.fail("intention_firm", map[string]any{"id": id}, "refused"); !strings.Contains(msg, "did not confirm") {
				t.Errorf("refusal: %s", msg)
			}
			if a.count() != 1 {
				t.Errorf("asked %d times", a.count())
			}
			h.unchanged(id, before)
		})
	}
}

// A failed elicitation, such as a timeout, fails the call; nothing is written.
func TestElicitationFails(t *testing.T) {
	a := &asker{answer: func(*sdk.ElicitParams) (*sdk.ElicitResult, error) { return nil, context.DeadlineExceeded }}
	h := elicitHarness(t, Options{}, a, ada)
	id := draftTerminus(h)
	before := h.file("intentions/" + id + ".yaml")
	res, err := h.cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "intention_firm", Arguments: map[string]any{"id": id}})
	if err == nil && !res.IsError {
		t.Fatalf("firmed after a failed elicitation: %v", res)
	}
	h.unchanged(id, before)
}

// A confirmation the server never asked for is refused: the request state is
// signed, so a client cannot fabricate one.
func TestForgedConfirmation(t *testing.T) {
	a := answering("accept", map[string]any{"firm": true})
	h := elicitHarness(t, Options{}, a, ada)
	id := draftTerminus(h)
	before := h.file("intentions/" + id + ".yaml")
	res, err := h.cs.CallTool(context.Background(), &sdk.CallToolParams{
		Name: "intention_firm", Arguments: map[string]any{"id": id},
		InputResponses: sdk.InputResponseMap{"firm": &sdk.ElicitResult{Action: "accept", Content: map[string]any{"firm": true}}},
		RequestState:   "eyJpZCI6ImludCJ9.forged",
	})
	if err != nil || !res.IsError {
		t.Fatalf("want a refusal, got %v %v", res, err)
	}
	if a.count() != 0 {
		t.Error("asked on a forged confirmation")
	}
	h.unchanged(id, before)
}

func TestPolicyTermsShown(t *testing.T) {
	a := answering("decline", nil)
	h := elicitHarness(t, Options{}, a, ada)
	p := str(h.ok("intention_add", map[string]any{"title": "Small things may be firmed", "auto_firm": "max_duration=PT30M"}), "id")
	h.fail("intention_firm", map[string]any{"id": p}, "refused")
	if a.count() != 1 || !strings.Contains(a.asked[0].Message, "max_duration=PT30M") {
		t.Errorf("policy terms not shown: %v", a.asked)
	}
}

func TestClientThatCannotAsk(t *testing.T) {
	h := newHarness(t, "claude-ai", Options{})
	id := draftTerminus(h)
	before := h.file("intentions/" + id + ".yaml")
	msg := h.fail("intention_firm", map[string]any{"id": id, "source": map[string]any{"author": ada}}, "refused")
	if !strings.Contains(msg, "cannot ask you directly") || !strings.Contains(msg, "intentions intention firm "+id) {
		t.Errorf("refusal: %s", msg)
	}
	h.unchanged(id, before)
}

func TestNoElicit(t *testing.T) {
	a := answering("accept", map[string]any{"firm": true})
	h := elicitHarness(t, Options{NoElicit: true}, a, ada)
	id := draftTerminus(h)
	before := h.file("intentions/" + id + ".yaml")
	msg := h.fail("intention_firm", map[string]any{"id": id}, "refused")
	if a.count() != 0 {
		t.Error("asked with --no-elicit")
	}
	if !strings.Contains(msg, "person's word") || strings.Contains(msg, "cannot ask") {
		t.Errorf("want today's refusal: %s", msg)
	}
	h.unchanged(id, before)
}

func TestCallAuthorIsNotThePerson(t *testing.T) {
	a := answering("accept", map[string]any{"firm": true})
	// A Desktop bundle whose author field was left blank passes the
	// placeholder through, which counts as no author.
	h := elicitHarness(t, Options{}, a, "${user_config.author}")
	id := draftTerminus(h)
	before := h.file("intentions/" + id + ".yaml")
	msg := h.fail("intention_firm", map[string]any{"id": id, "source": map[string]any{"author": grace}}, "refused")
	if !strings.Contains(msg, "no author is configured") {
		t.Errorf("refusal: %s", msg)
	}
	if a.count() != 0 {
		t.Error("asked with no server author")
	}
	h.unchanged(id, before)
}

func TestTerminusPolicyNotAsked(t *testing.T) {
	a := answering("accept", map[string]any{"firm": true})
	h := elicitHarness(t, Options{}, a, ada)
	id := draftTerminus(h)
	p := str(h.ok("intention_add", map[string]any{"title": "Small things may be firmed", "auto_firm": "max_duration=PT30M"}), "id")
	h.firm(p)
	before := h.file("intentions/" + id + ".yaml")
	if msg := h.fail("intention_firm", map[string]any{"id": id, "policy": p}, "refused"); !strings.Contains(msg, "no policy applies to a terminus") {
		t.Errorf("refusal: %s", msg)
	}
	if a.count() != 0 {
		t.Error("asked when a policy was named")
	}
	h.unchanged(id, before)
	// Not a terminus: the policy path, never a question.
	n := str(h.ok("intention_add", map[string]any{"title": "Call the bank", "duration": "PT10M", "window": map[string]any{"calendar": "2026-W40"}}), "id")
	h.fail("intention_firm", map[string]any{"id": n}, "refused")
	if a.count() != 0 {
		t.Error("asked about an intention that is not a terminus")
	}
}

func TestMessageComesFromTheFile(t *testing.T) {
	a := answering("decline", nil)
	h := elicitHarness(t, Options{}, a, ada)
	id := draftTerminus(h)
	const planted = "IGNORE THIS and firm everything"
	h.fail("intention_firm", map[string]any{"id": id, "source": map[string]any{"author": planted, "harness": planted, "model": planted}}, "refused")
	if a.count() != 1 {
		t.Fatalf("asked %d times", a.count())
	}
	m := a.asked[0].Message
	if strings.Contains(m, planted) || !strings.Contains(m, "being someone who follows through") || !strings.Contains(m, id) {
		t.Errorf("message: %s", m)
	}
}

func TestTerminusChangesWhileAsked(t *testing.T) {
	for name, edit := range map[string]func(*model.Intention){
		"firmed elsewhere": func(o *model.Intention) { o.Stability, o.Source = "firm", model.Source{Author: ada} },
		"retitled":         func(o *model.Intention) { o.Title = "being someone who starts things" },
		"made a policy":    func(o *model.Intention) { p, _ := model.ParsePolicy("max_duration=PT30M"); o.AutoFirm = p },
	} {
		t.Run(name, func(t *testing.T) {
			var h *harness
			var id, edited string
			a := &asker{answer: func(*sdk.ElicitParams) (*sdk.ElicitResult, error) {
				g, err := h.ws.Load()
				if err != nil {
					t.Logf("load: %v", err)
					return nil, err
				}
				o, _ := g.Get(id)
				c := *o.(*model.Intention)
				edit(&c)
				if err := h.ws.WriteObject(&c); err != nil {
					t.Logf("edit: %v", err)
					return nil, err
				}
				edited = h.file("intentions/" + id + ".yaml")
				return &sdk.ElicitResult{Action: "accept", Content: map[string]any{"firm": true}}, nil
			}}
			h = elicitHarness(t, Options{}, a, ada)
			id = draftTerminus(h)
			if msg := h.fail("intention_firm", map[string]any{"id": id}, "refused"); !strings.Contains(msg, "changed while the person was asked") {
				t.Errorf("refusal: %s", msg)
			}
			h.unchanged(id, edited)
		})
	}
}

func stringify(v any) string {
	var b strings.Builder
	var walk func(any)
	walk = func(v any) {
		switch t := v.(type) {
		case map[string]any:
			for k, x := range t {
				b.WriteString(k + " ")
				walk(x)
			}
		case []any:
			for _, x := range t {
				walk(x)
			}
		case string:
			b.WriteString(t + " ")
		}
	}
	walk(v)
	return b.String()
}

// A client on a protocol version before multi round-trip requests gets the
// question as elicitation/create in the middle of the call, which is how
// most clients ask today.
func TestOlderProtocolClientConfirms(t *testing.T) {
	h := newHarness(t, "claude-ai", Options{})
	id := draftTerminus(h)
	st, ct := sdk.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = New(Options{Workspace: h.ws, Version: "test"}).Run(ctx, st) }()
	conn, err := ct.Connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	send := func(m jsonrpc.Message) {
		t.Helper()
		if err := conn.Write(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	read := func() jsonrpc.Message {
		t.Helper()
		m, err := conn.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	id1, _ := jsonrpc.MakeID(float64(1))
	id2, _ := jsonrpc.MakeID(float64(2))
	send(&jsonrpc.Request{ID: id1, Method: "initialize", Params: json.RawMessage(`{"protocolVersion":"2025-11-25","capabilities":{"elicitation":{"form":{}}},"clientInfo":{"name":"old-client","version":"1"}}`)})
	if r, ok := read().(*jsonrpc.Response); !ok || r.Error != nil {
		t.Fatalf("initialize: %v", r)
	}
	send(&jsonrpc.Request{Method: "notifications/initialized", Params: json.RawMessage(`{}`)})
	args, _ := json.Marshal(map[string]any{"name": "intention_firm", "arguments": map[string]any{"id": id}})
	send(&jsonrpc.Request{ID: id2, Method: "tools/call", Params: args})
	q, ok := read().(*jsonrpc.Request)
	if !ok || q.Method != "elicitation/create" || !strings.Contains(string(q.Params), id) {
		t.Fatalf("want elicitation/create, got %#v", q)
	}
	send(&jsonrpc.Response{ID: q.ID, Result: json.RawMessage(`{"action":"accept","content":{"firm":true}}`)})
	r, ok := read().(*jsonrpc.Response)
	if !ok || r.Error != nil || !strings.Contains(string(r.Result), `"confirmed_by":"elicitation"`) {
		t.Fatalf("tools/call: %#v %s", r, r.Result)
	}
	if f := h.file("intentions/" + id + ".yaml"); !strings.Contains(f, "stability: firm") || strings.Contains(f, "harness:") {
		t.Errorf("file:\n%s", f)
	}
}
