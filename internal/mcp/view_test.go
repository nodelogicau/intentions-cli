package mcp

import (
	"context"
	"regexp"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/intentions-cli/internal/model"
)

// appUI is what Claude Desktop declares: MCP Apps with HTML views.
func appUI() map[string]any {
	return map[string]any{uiExtension: map[string]any{"mimeTypes": []any{appMIME}}}
}

// viewHarness connects a client that can show views and, with elicit, also
// answer elicitations.
func viewHarness(t *testing.T, opts Options, author string, elicit bool) *harness {
	t.Helper()
	co := &sdk.ClientOptions{Capabilities: &sdk.ClientCapabilities{Extensions: appUI()}}
	if elicit {
		co.ElicitationHandler = answering("decline", nil).handler
	}
	return newHarnessWith(t, "local-agent-mode-intentions", opts, co, author)
}

// openView does what the view does when it opens: it asks for the message
// and the state to answer with.
func (h *harness) openView(id string) (msg, state string) {
	h.t.Helper()
	r := h.ok(toolAskOpen, map[string]any{"id": id})
	return str(r, "message"), str(r, "state")
}

func TestPersonFirmsInView(t *testing.T) {
	h := viewHarness(t, Options{Author: grace}, ada, false)
	id := draftTerminus(h)
	before := h.file("intentions/" + id + ".yaml")

	r := h.ok("terminus_ask", map[string]any{"id": id})
	if r["id"] != id || r["asked"] != "view" || r["state"] != nil {
		t.Errorf("ask result: %v", r)
	}
	h.unchanged(id, before)

	msg, st := h.openView(id)
	for _, want := range []string{"being someone who follows through", "Finishing what I start.", ada, id} {
		if !strings.Contains(msg, want) {
			t.Errorf("message lacks %q: %s", want, msg)
		}
	}
	if st == "" {
		t.Fatal("no state")
	}
	h.unchanged(id, before)

	r = h.ok(toolAskAnswer, map[string]any{"state": st, "firm": true})
	if r["confirmed_by"] != "view" || obj(r)["stability"] != "firm" {
		t.Errorf("answer result: %v", r)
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
	if v := h.ok("validate", map[string]any{}); v["ok"] != true || strings.Contains(stringify(v), id) {
		t.Errorf("validate reports on the firmed terminus: %v", v)
	}

	// Firm now: asking is refused, the view shows it as firm, and the same
	// answer cannot be replayed.
	h.fail("terminus_ask", map[string]any{"id": id}, "refused")
	if o := h.ok(toolAskOpen, map[string]any{"id": id}); o["already_firm"] != true || o["state"] != nil {
		t.Errorf("open on a firm terminus: %v", o)
	}
	after := h.file("intentions/" + id + ".yaml")
	h.fail(toolAskAnswer, map[string]any{"state": st, "firm": true}, "refused")
	h.unchanged(id, after)
}

func TestPersonDeclinesInView(t *testing.T) {
	h := viewHarness(t, Options{}, ada, false)
	id := draftTerminus(h)
	before := h.file("intentions/" + id + ".yaml")
	_, st := h.openView(id)
	if msg := h.fail(toolAskAnswer, map[string]any{"state": st, "firm": false}, "refused"); !strings.Contains(msg, "did not confirm") {
		t.Errorf("refusal: %s", msg)
	}
	h.unchanged(id, before)
}

func TestViewStateNotIssued(t *testing.T) {
	h := viewHarness(t, Options{}, ada, false)
	id := draftTerminus(h)
	before := h.file("intentions/" + id + ".yaml")
	_, st := h.openView(id)
	ver := str(h.ok("intention_show", map[string]any{"id": id}), "version")
	other := New(Options{Workspace: h.ws, Version: "test"})
	for name, forged := range map[string]string{
		"altered":         strings.Replace(st, st[:4], "AAAA", 1),
		"other process":   other.signState(firmState{ID: id, Version: ver, Message: digest(firmMessage(mustIntention(t, h, id))), Purpose: purposeView}),
		"for elicitation": h.srv.signState(firmState{ID: id, Version: ver, Message: digest(firmMessage(mustIntention(t, h, id))), Purpose: purposeElicitation}),
		"empty":           "",
	} {
		t.Run(name, func(t *testing.T) {
			h.t = t
			h.fail(toolAskAnswer, map[string]any{"state": forged, "firm": true}, "refused")
			h.unchanged(id, before)
		})
	}
}

func TestElicitationRefusesViewState(t *testing.T) {
	h := viewHarness(t, Options{}, ada, false)
	id := draftTerminus(h)
	before := h.file("intentions/" + id + ".yaml")
	_, st := h.openView(id)
	req := &sdk.CallToolRequest{Params: &sdk.CallToolParamsRaw{
		Name:           "intention_firm",
		RequestState:   st,
		InputResponses: sdk.InputResponseMap{firmInput: &sdk.ElicitResult{Action: "accept", Content: map[string]any{"firm": true}}},
	}}
	if res, _ := h.srv.firmConfirmed(req, firmIn{ID: id}); res == nil || !res.IsError {
		t.Errorf("a view's state was accepted as an elicitation's: %v", res)
	}
	h.unchanged(id, before)
}

func mustIntention(t *testing.T, h *harness, id string) *model.Intention {
	t.Helper()
	g, err := h.ws.Load()
	if err != nil {
		t.Fatal(err)
	}
	o, ok := g.Get(id)
	if !ok {
		t.Fatalf("%s not found", id)
	}
	return o.(*model.Intention)
}

func TestTerminusChangesAfterViewOpens(t *testing.T) {
	for name, edit := range map[string]func(*model.Intention){
		"firmed elsewhere": func(o *model.Intention) { o.Stability, o.Source = "firm", model.Source{Author: ada} },
		"retitled":         func(o *model.Intention) { o.Title = "being someone who starts things" },
		"made a policy":    func(o *model.Intention) { p, _ := model.ParsePolicy("max_duration=PT30M"); o.AutoFirm = p },
	} {
		t.Run(name, func(t *testing.T) {
			h := viewHarness(t, Options{}, ada, false)
			id := draftTerminus(h)
			_, st := h.openView(id)
			c := *mustIntention(t, h, id)
			edit(&c)
			if err := h.ws.WriteObject(&c); err != nil {
				t.Fatal(err)
			}
			edited := h.file("intentions/" + id + ".yaml")
			if msg := h.fail(toolAskAnswer, map[string]any{"state": st, "firm": true}, "refused"); !strings.Contains(msg, "changed while the person was asked") {
				t.Errorf("refusal: %s", msg)
			}
			h.unchanged(id, edited)
		})
	}
}

func TestViewMessageComesFromTheFile(t *testing.T) {
	h := viewHarness(t, Options{}, ada, false)
	p := str(h.ok("intention_add", map[string]any{"title": "Small things may be firmed", "auto_firm": "max_duration=PT30M"}), "id")
	msg, _ := h.openView(p)
	for _, want := range []string{"Small things may be firmed", ada, p, "max_duration=PT30M"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message lacks %q: %s", want, msg)
		}
	}
}

func TestClientThatCannotShowViews(t *testing.T) {
	h := newHarness(t, "claude-ai", Options{})
	id := draftTerminus(h)
	before := h.file("intentions/" + id + ".yaml")
	for _, name := range []string{"terminus_ask", toolAskOpen} {
		if msg := h.fail(name, map[string]any{"id": id}, "refused"); !strings.Contains(msg, "intentions intention firm "+id) {
			t.Errorf("%s refusal: %s", name, msg)
		}
	}
	h.fail(toolAskAnswer, map[string]any{"state": "x.y", "firm": true}, "refused")
	h.unchanged(id, before)
	// intention_firm names the CLI, not terminus_ask.
	if msg := h.fail("intention_firm", map[string]any{"id": id}, "refused"); strings.Contains(msg, "terminus_ask") {
		t.Errorf("intention_firm refusal names terminus_ask: %s", msg)
	}
}

func TestAppOnlyToolsListed(t *testing.T) {
	for name, tc := range map[string]struct {
		h    func(*testing.T) *harness
		want bool
	}{
		"can show views":    {func(t *testing.T) *harness { return viewHarness(t, Options{}, ada, false) }, true},
		"cannot show views": {func(t *testing.T) *harness { return newHarness(t, "claude-code", Options{}) }, false},
		"elicits as well":   {func(t *testing.T) *harness { return viewHarness(t, Options{}, ada, true) }, false},
		"asking turned off": {func(t *testing.T) *harness { return viewHarness(t, Options{NoAsk: true}, ada, false) }, false},
		"remote":            {func(t *testing.T) *harness { return viewHarness(t, Options{Remote: true}, ada, false) }, false},
	} {
		t.Run(name, func(t *testing.T) {
			h := tc.h(t)
			res, err := h.cs.ListTools(context.Background(), nil)
			if err != nil {
				t.Fatal(err)
			}
			if res.CacheScope != "private" {
				t.Errorf("cacheScope %q", res.CacheScope)
			}
			got := map[string]*sdk.Tool{}
			for _, tl := range res.Tools {
				got[tl.Name] = tl
			}
			if got["terminus_ask"] == nil {
				t.Error("terminus_ask not listed")
			} else if ui, _ := got["terminus_ask"].Meta["ui"].(map[string]any); ui["resourceUri"] != askViewURI {
				t.Errorf("terminus_ask meta: %v", got["terminus_ask"].Meta)
			}
			for _, n := range []string{toolAskOpen, toolAskAnswer} {
				if (got[n] != nil) != tc.want {
					t.Errorf("%s listed = %v, want %v", n, got[n] != nil, tc.want)
				}
				if got[n] != nil {
					ui, _ := got[n].Meta["ui"].(map[string]any)
					if v, _ := ui["visibility"].([]any); len(v) != 1 || v[0] != "app" {
						t.Errorf("%s visibility: %v", n, got[n].Meta)
					}
				}
			}
		})
	}
}

func TestViewRefusals(t *testing.T) {
	t.Run("client can elicit", func(t *testing.T) {
		h := viewHarness(t, Options{}, ada, true)
		id := draftTerminus(h)
		if msg := h.fail("terminus_ask", map[string]any{"id": id}, "refused"); !strings.Contains(msg, "intention_firm") {
			t.Errorf("refusal: %s", msg)
		}
	})
	t.Run("asking turned off", func(t *testing.T) {
		h := viewHarness(t, Options{NoAsk: true}, ada, false)
		id := draftTerminus(h)
		if msg := h.fail("terminus_ask", map[string]any{"id": id}, "refused"); !strings.Contains(msg, "intentions intention firm "+id) {
			t.Errorf("refusal: %s", msg)
		}
		if msg := h.fail("intention_firm", map[string]any{"id": id}, "refused"); strings.Contains(msg, "terminus_ask") {
			t.Errorf("intention_firm refusal names terminus_ask with --no-ask: %s", msg)
		}
	})
	t.Run("remote", func(t *testing.T) {
		h := viewHarness(t, Options{Remote: true}, ada, false)
		id := draftTerminus(h)
		before := h.file("intentions/" + id + ".yaml")
		for _, name := range []string{"terminus_ask", toolAskOpen} {
			if msg := h.fail(name, map[string]any{"id": id}, "refused"); !strings.Contains(msg, "remote session") {
				t.Errorf("%s refusal: %s", name, msg)
			}
		}
		h.unchanged(id, before)
	})
	t.Run("not a terminus", func(t *testing.T) {
		h := viewHarness(t, Options{}, ada, false)
		id := str(h.ok("intention_add", map[string]any{"title": "Write the report", "duration": "PT90M", "window": map[string]any{"calendar": "2026-W40"}}), "id")
		for _, name := range []string{"terminus_ask", toolAskOpen} {
			if msg := h.fail(name, map[string]any{"id": id}, "refused"); !strings.Contains(msg, "not a terminus") {
				t.Errorf("%s refusal: %s", name, msg)
			}
		}
	})
	t.Run("no author", func(t *testing.T) {
		h := viewHarness(t, Options{}, "${user_config.author}", false)
		id := str(h.ok("intention_add", map[string]any{"title": "being someone who follows through", "source": map[string]any{"author": ada}}), "id")
		for _, name := range []string{"terminus_ask", toolAskOpen} {
			if msg := h.fail(name, map[string]any{"id": id}, "refused"); !strings.Contains(msg, "no author") {
				t.Errorf("%s refusal: %s", name, msg)
			}
		}
	})
}

func TestIntentionFirmNamesTerminusAsk(t *testing.T) {
	h := viewHarness(t, Options{}, ada, false)
	id := draftTerminus(h)
	before := h.file("intentions/" + id + ".yaml")
	if msg := h.fail("intention_firm", map[string]any{"id": id}, "refused"); !strings.Contains(msg, "terminus_ask{id: "+id+"}") {
		t.Errorf("refusal: %s", msg)
	}
	h.unchanged(id, before)
}

func TestViewResource(t *testing.T) {
	h := viewHarness(t, Options{}, ada, false)
	rr, err := h.cs.ReadResource(context.Background(), &sdk.ReadResourceParams{URI: askViewURI})
	if err != nil || len(rr.Contents) != 1 {
		t.Fatalf("read: %v %v", rr, err)
	}
	c := rr.Contents[0]
	if c.MIMEType != appMIME || c.Text != terminusAskHTML || !strings.Contains(c.Text, toolAskOpen) || !strings.Contains(c.Text, toolAskAnswer) {
		t.Errorf("resource: %s %d bytes", c.MIMEType, len(c.Text))
	}
	// The view loads nothing from outside: no remote scripts, styles or images.
	if m := regexp.MustCompile(`(?i)(src|href)\s*=\s*["']?\s*(https?:)?//`).FindString(c.Text); m != "" {
		t.Errorf("view makes an external request: %s", m)
	}
	if strings.Contains(c.Text, "fetch(") || strings.Contains(c.Text, "XMLHttpRequest") || strings.Contains(c.Text, "@import") {
		t.Error("view makes requests of its own")
	}
}
