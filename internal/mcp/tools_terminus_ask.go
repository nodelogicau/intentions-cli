package mcp

import (
	"context"
	_ "embed"
	"fmt"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/intentions-cli/internal/apperr"
	"github.com/nodelogicau/intentions-cli/internal/model"
	"github.com/nodelogicau/intentions-cli/internal/projection"
	"github.com/nodelogicau/intentions-cli/internal/store"
)

// MCP Apps: a host declaring this extension renders a tool's ui:// resource
// as a view in the conversation, and keeps tools whose visibility is ["app"]
// from the model.
const (
	uiExtension = "io.modelcontextprotocol/ui"
	appMIME     = "text/html;profile=mcp-app"
	askViewURI  = "ui://intentions/terminus-ask.html"
)

// The app-only tools: the view calls them, the model never sees them.
const (
	toolAskOpen   = "terminus_ask_open"
	toolAskAnswer = "terminus_ask_answer"
)

//go:embed terminus_ask.html
var terminusAskHTML string

// declaresAppUI reports whether the client declared MCP Apps with HTML views.
func declaresAppUI(c *sdk.ClientCapabilities) bool {
	if c == nil {
		return false
	}
	ext, ok := c.Extensions[uiExtension].(map[string]any)
	if !ok {
		return false
	}
	switch types := ext["mimeTypes"].(type) {
	case []any:
		for _, t := range types {
			if t == appMIME {
				return true
			}
		}
	case []string:
		return has(types, appMIME)
	}
	return false
}

// canShowView reports whether the person can be asked through the view in
// this session: stdio, MCP Apps declared, no elicitation (which is asked
// instead), and asking not turned off.
func (s *Server) canShowView(c *sdk.ClientCapabilities) bool {
	return !s.opts.Remote && !s.opts.NoAsk && declaresAppUI(c) && !elicits(c)
}

// notByView is the refusal for a session that cannot ask through the view,
// saying how the person can firm id instead.
func (s *Server) notByView(c *sdk.ClientCapabilities, id string) error {
	cli := fmt.Sprintf("firm it with `intentions intention firm %s`", id)
	switch {
	case s.opts.NoAsk:
		return apperr.Refused("this server does not ask the person through the client (--no-ask); %s", cli)
	case elicits(c):
		return apperr.Refused("this client can ask the person directly: call intention_firm{id: %s} instead", id)
	case s.opts.Remote:
		return apperr.Refused("a remote session cannot ask the person through a view; %s", cli)
	default:
		return apperr.Refused("this client cannot show the confirmation view; %s", cli)
	}
}

func (s *Server) registerTerminusAsk() {
	s.srv.AddResource(&sdk.Resource{
		URI: askViewURI, Name: "terminus-ask", Title: "Firm a terminus", MIMEType: appMIME,
		Description: "The view in which the person firms a terminus: shown by terminus_ask.",
	}, func(ctx context.Context, req *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
		return &sdk.ReadResourceResult{Contents: []*sdk.ResourceContents{{URI: askViewURI, MIMEType: appMIME, Text: terminusAskHTML}}}, nil
	})
	sdk.AddTool(s.srv, &sdk.Tool{Name: "terminus_ask", Annotations: readOnly,
		Meta:        sdk.Meta{"ui": map[string]any{"resourceUri": askViewURI}, "ui/resourceUri": askViewURI},
		Description: "Show the person a view in the conversation where they can firm a tentative terminus themselves, with one click. Writes nothing: only the person's click firms it, as their own act, and you are told the outcome. Call it only when the person has asked to firm a terminus and intention_firm's refusal named terminus_ask; never because they sound sure. After calling it, wait for their answer."},
		s.terminusAsk)
	appOnly := sdk.Meta{"ui": map[string]any{"resourceUri": askViewURI, "visibility": []string{"app"}}}
	sdk.AddTool(s.srv, &sdk.Tool{Name: toolAskOpen, Annotations: readOnly, Meta: appOnly,
		Description: "For the terminus_ask view only: the message to show the person and the state to answer with."},
		s.terminusAskOpen)
	sdk.AddTool(s.srv, &sdk.Tool{Name: toolAskAnswer, Annotations: additive, Meta: appOnly,
		Description: "For the terminus_ask view only: the person's answer."},
		s.terminusAskAnswer)
}

// hideAppOnly leaves the app-only tools out of tools/list for a session that
// cannot show the view, so a client ignoring visibility never offers them to
// its model, and marks every list private to its session.
func (s *Server) hideAppOnly(next sdk.MethodHandler) sdk.MethodHandler {
	return func(ctx context.Context, method string, req sdk.Request) (sdk.Result, error) {
		res, err := next(ctx, method, req)
		lr, ok := res.(*sdk.ListToolsResult)
		if method != "tools/list" || err != nil || !ok {
			return res, err
		}
		r, _ := req.(*sdk.ListToolsRequest)
		out := *lr
		out.CacheScope = "private"
		if !s.canShowView(clientCaps(r)) {
			out.Tools = nil
			for _, t := range lr.Tools {
				if t.Name != toolAskOpen && t.Name != toolAskAnswer {
					out.Tools = append(out.Tools, t)
				}
			}
		}
		return &out, nil
	}
}

type askIn struct {
	ID string `json:"id" jsonschema:"the tentative terminus the person has asked to firm"`
}

// askable loads id and checks it is a tentative, unretired terminus with a
// person to attribute the firm to. firm reports a terminus already firm,
// which the view shows rather than refuses.
func (s *Server) askable(id string) (g *store.Graph, t *model.Intention, firm bool, err error) {
	if g, err = s.load(); err != nil {
		return nil, nil, false, err
	}
	if t, err = getIntention(g, id); err != nil {
		return nil, nil, false, err
	}
	if !t.IsTerminus() {
		return nil, nil, false, apperr.Refused("%s is not a terminus; only a terminus is firmed by asking the person. Use intention_firm with a policy", id)
	}
	if err = model.CheckNotRetired(t); err != nil {
		return nil, nil, false, err
	}
	if t.Stability == "firm" {
		return g, t, true, nil
	}
	if s.personAuthor() == "" {
		return nil, nil, false, apperr.Refused("no author is configured for this server (--author, %s or defaults.source.author in intentions.yaml), so there is no person to ask to firm %s; firm it with `intentions intention firm %s`", EnvAuthor, id, id)
	}
	return g, t, false, nil
}

func (s *Server) terminusAsk(ctx context.Context, req *sdk.CallToolRequest, in askIn) (*sdk.CallToolResult, any, error) {
	c := clientCaps(req)
	if !s.canShowView(c) {
		return errResult(s.notByView(c, in.ID)), nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, t, firm, err := s.askable(in.ID)
	if err != nil {
		return errResult(err), nil, nil
	}
	if firm {
		return errResult(apperr.Refused("%s is already firm", in.ID)), nil, nil
	}
	out := map[string]any{"id": t.ID, "title": t.Title, "asked": purposeView}
	return okResult(fmt.Sprintf("The person has been shown whether to firm the terminus %q (%s). Wait for their answer: the view tells you when they have given it, or read it with intention_show.", t.Title, t.ID)), out, nil
}

func (s *Server) terminusAskOpen(ctx context.Context, req *sdk.CallToolRequest, in askIn) (*sdk.CallToolResult, any, error) {
	c := clientCaps(req)
	if !s.canShowView(c) {
		return errResult(s.notByView(c, in.ID)), nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, t, firm, err := s.askable(in.ID)
	if err != nil {
		return errResult(err), nil, nil
	}
	if firm {
		return okResult(t.ID + " is already firm"), map[string]any{"id": t.ID, "title": t.Title, "already_firm": true, "message": fmt.Sprintf("The terminus %q is already firm.", t.Title)}, nil
	}
	msg := firmMessage(t)
	ver, err := projection.Version(t)
	if err != nil {
		return errResult(err), nil, nil
	}
	st := s.signState(firmState{ID: t.ID, Version: ver, Message: digest(msg), Purpose: purposeView})
	return okResult("Asking the person"), map[string]any{"id": t.ID, "title": t.Title, "message": msg, "state": st}, nil
}

type askAnswerIn struct {
	State string `json:"state" jsonschema:"the state terminus_ask_open returned"`
	Firm  bool   `json:"firm" jsonschema:"true when the person chose to firm it"`
}

func (s *Server) terminusAskAnswer(ctx context.Context, req *sdk.CallToolRequest, in askAnswerIn) (*sdk.CallToolResult, any, error) {
	st, ok := s.openState(in.State)
	c := clientCaps(req)
	if !s.canShowView(c) {
		return errResult(s.notByView(c, st.ID)), nil, nil
	}
	if !ok || st.Purpose != purposeView {
		return errResult(apperr.Refused("this answer is not to a question this server asked; nothing was written")), nil, nil
	}
	if !in.Firm {
		return errResult(apperr.Refused("the person did not confirm firming %s; nothing was written", st.ID)), nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	res, out := s.firmAsShown(st, purposeView)
	return res, out, nil
}
