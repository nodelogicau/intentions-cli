package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// ReadClientName is the client name the REST views' in-process session gives.
const ReadClientName = "rest"

// reader is one in-process MCP session the REST views call read-only tools
// through, so a view's value is the tool's by construction.
type reader struct {
	once     sync.Once
	err      error
	cs       *sdk.ClientSession
	readOnly map[string]bool
}

func (s *Server) connectReader() (*reader, error) {
	r := &s.reader
	r.once.Do(func() {
		st, ct := sdk.NewInMemoryTransports()
		ctx := context.Background()
		if _, err := s.srv.Connect(ctx, st, nil); err != nil {
			r.err = err
			return
		}
		cs, err := sdk.NewClient(&sdk.Implementation{Name: ReadClientName, Version: s.opts.Version}, nil).Connect(ctx, ct, nil)
		if err != nil {
			r.err = err
			return
		}
		r.cs, r.readOnly = cs, map[string]bool{}
		for t, err := range cs.Tools(ctx, nil) {
			if err != nil {
				r.err = err
				return
			}
			if t.Annotations != nil && t.Annotations.ReadOnlyHint {
				r.readOnly[t.Name] = true
			}
		}
	})
	return r, r.err
}

// CallRead calls the read-only tool name with args in-process and returns its
// structured result. isError reports an error result, whose value is then
// {"error": {"code", "message"}}. err is a failure to make the call at all,
// including naming a tool that is not read-only.
func (s *Server) CallRead(ctx context.Context, name string, args map[string]any) (value map[string]any, isError bool, err error) {
	r, err := s.connectReader()
	if err != nil {
		return nil, false, err
	}
	if !r.readOnly[name] {
		return nil, false, fmt.Errorf("%s is not a read-only tool", name)
	}
	res, err := r.cs.CallTool(ctx, &sdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		return nil, false, err
	}
	if res.StructuredContent == nil {
		msg := "no result"
		if len(res.Content) > 0 {
			if tc, ok := res.Content[0].(*sdk.TextContent); ok {
				msg = tc.Text
			}
		}
		if res.IsError {
			// The SDK refused the arguments against the tool's input schema
			// before the tool ran: the caller's input was wrong.
			return map[string]any{"error": map[string]any{"code": "usage", "message": msg}}, true, nil
		}
		return nil, false, fmt.Errorf("%s: %s", name, msg)
	}
	b, err := json.Marshal(res.StructuredContent)
	if err != nil {
		return nil, false, err
	}
	if err := json.Unmarshal(b, &value); err != nil {
		return nil, false, err
	}
	return value, res.IsError, nil
}
