// Package resolve matches an intention's demand against the availability of
// every required particular and produces ranked candidate placements. It
// never chooses: Select is a recorded act the caller performs on the person's
// word or under a policy they hold. Generate materialises instances of
// recurring intentions in a workspace older than intentions/0.3. Everything here is pure over a loaded graph except
// Generate and Select, which write through the workspace they are given.
package resolve

import (
	"fmt"
	"sort"
	"time"

	"github.com/nodelogicau/intentions-cli/internal/model"
	"github.com/nodelogicau/intentions-cli/internal/store"
	"github.com/nodelogicau/intentions-cli/internal/temporal"
)

// Env is everything resolution needs beyond the intention.
type Env struct {
	G       *store.Graph
	WS      *store.Workspace
	Ctx     temporal.Context // Now must be set
	Step    temporal.Duration
	Horizon temporal.Duration
	Scope   string
}

// NewEnv builds an Env from a workspace and graph at now, with the
// configuration's defaults. Under intentions/0.3 it puts the occurrences in
// view into the graph, so that everything reading the Env sees them.
func NewEnv(ws *store.Workspace, g *store.Graph, now time.Time) Env {
	g.View(now, ws.Config.ResolverHorizon())
	return Env{G: g, WS: ws, Ctx: ws.Config.Context(now), Step: ws.Config.Step(), Horizon: ws.Config.ResolverHorizon(), Scope: ws.Config.ResolverScope()}
}

func (e Env) now() time.Time {
	if e.Ctx.Now.IsZero() {
		return time.Now()
	}
	return e.Ctx.Now
}

func (e Env) stepDuration() time.Duration {
	d := e.Step
	if d.IsZero() {
		d = temporal.Duration{Minutes: 15}
	}
	return time.Duration(d.Hours)*time.Hour + time.Duration(d.Minutes)*time.Minute + time.Duration(d.Seconds)*time.Second
}

// goDuration converts a nominal duration to a time.Duration for placement
// arithmetic, using calendar arithmetic from a reference instant.
func goDuration(from time.Time, d temporal.Duration) time.Duration {
	return temporal.AddDuration(from, d).Sub(from)
}

func scopeRank(s string) int {
	for i, x := range model.Scopes {
		if x == s {
			return i
		}
	}
	return -1
}

// Placed is a placed object as resolution and consistency see it: an
// interval, the particulars whose time it occupies, and how costly it is to
// reconsider.
type Placed struct {
	ID          string
	Type        model.Type
	Interval    temporal.Interval
	Particulars []string          // whose time this occupies
	Firm        bool              // a firm intention; a commitment uses Statuses
	Statuses    map[string]string // a commitment's party statuses by URI
	Activity    string
	Location    string
	Object      model.Object
}

// FirmFor reports what reconsidering this placement would cost the named
// particular: a firm intention costs everyone the same, while a commitment
// costs that party a commitment of will only where their own entry is
// accepted. Another party's acceptance is not this party's cost.
func (p Placed) FirmFor(uri string) bool {
	if p.Statuses == nil {
		return p.Firm
	}
	return p.Statuses[uri] == "accepted"
}

// Tracks reports whether the workspace has anything to say about a
// particular's time: it holds at least one availability whose subject is that
// URI, in any state. A retired or expired record still counts, because it is
// still the workspace speaking about them. Holding none is silence, not a
// declaration that they are busy.
func (e Env) Tracks(uri string) bool {
	for _, av := range e.G.Availabilities() {
		if av.Subject == uri {
			return true
		}
	}
	return false
}

// PlacedObjects returns every unretired placed intention and every unretired
// opaque commitment, with their intervals in the environment's context.
// Transparent commitments occupy no time and are never included.
func (e Env) PlacedObjects() []Placed {
	var out []Placed
	// A commitment occupies a party's time exactly where that party's own
	// entry is tentative or accepted: a decline frees the decliner and
	// nobody else. Where it fulfils an intention, the pair counts once
	// against each particular, so the statuses are recorded here and the
	// intention below claims only what the commitment does not.
	// Only a commitment at the intention's own interval stands in for it; an
	// adopted event that has since moved occupies its new time, and the
	// intention still occupies its old one until it is adopted again.
	fulfils := map[string]map[string]string{}
	for _, c := range e.G.Commitments() {
		if c.Retired == nil && c.Placement != nil && c.Intention != "" && !c.IsTransparent() && e.sameInterval(c) {
			statuses := map[string]string{}
			for _, p := range c.Parties {
				statuses[p.URI] = p.Status
			}
			fulfils[c.Intention] = statuses
		}
	}
	for _, in := range e.G.Intentions() {
		if in.Retired != nil || in.Placement == nil {
			continue
		}
		parts := append([]string{in.Subject}, in.Parties...)
		if statuses, ok := fulfils[in.ID]; ok {
			// The commitment covers everyone it occupies. The subject's own
			// placement stands whatever they answered, so a declining subject
			// keeps consuming through it; any other decliner is freed.
			var own []string
			for _, uri := range parts {
				status, listed := statuses[uri]
				if !listed || (status == "declined" && uri == in.Subject) {
					own = append(own, uri)
				}
			}
			parts = own
		}
		if len(parts) == 0 {
			continue
		}
		out = append(out, Placed{ID: in.ID, Type: model.TypeIntention, Interval: in.Placement.Bounds(e.Ctx),
			Particulars: parts, Firm: in.Stability == "firm", Activity: in.Activity, Location: in.Placement.Location, Object: in})
	}
	for _, c := range e.G.Commitments() {
		if c.Retired != nil || c.Placement == nil || c.IsTransparent() {
			continue
		}
		var parts []string
		statuses := map[string]string{}
		for _, p := range c.Parties {
			statuses[p.URI] = p.Status
			if p.Status != "declined" {
				parts = append(parts, p.URI)
			}
		}
		if len(parts) == 0 {
			continue // occupies nobody
		}
		activity := ""
		if c.Intention != "" {
			if in, ok := e.G.Get(c.Intention); ok {
				if ii, ok := in.(*model.Intention); ok {
					activity = ii.Activity
				}
			}
		}
		out = append(out, Placed{ID: c.ID, Type: model.TypeCommitment, Interval: c.Placement.Bounds(e.Ctx), Particulars: parts, Statuses: statuses, Activity: activity, Location: c.Placement.Location, Object: c})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Involves reports whether the placed object occupies the particular's time.
func (p Placed) Involves(uri string) bool {
	for _, x := range p.Particulars {
		if x == uri {
			return true
		}
	}
	return false
}

// PlacedInterval returns the interval of a placed object by id, when it is
// unretired and placed. Retired and cancelled objects count as unplaced.
func (e Env) PlacedInterval(id string) (temporal.Interval, bool) {
	obj, ok := e.G.Get(id)
	if !ok || obj.GetRetired() != nil {
		return temporal.Interval{}, false
	}
	switch o := obj.(type) {
	case *model.Intention:
		if o.Placement != nil {
			return o.Placement.Bounds(e.Ctx), true
		}
	case *model.Commitment:
		if o.Placement != nil {
			return o.Placement.Bounds(e.Ctx), true
		}
	}
	return temporal.Interval{}, false
}

// InCycle reports whether the intention is in a serves cycle.
func (e Env) InCycle(id string) []string {
	for _, scc := range stronglyConnected(e.G) {
		for _, m := range scc {
			if m == id {
				sort.Strings(scc)
				return scc
			}
		}
	}
	return nil
}

// stronglyConnected is Tarjan over the serves graph, duplicated from the
// query package to keep resolve free of a dependency on validate.
func stronglyConnected(g *store.Graph) [][]string {
	index := 0
	indices, low := map[string]int{}, map[string]int{}
	onStack := map[string]bool{}
	var stack []string
	var out [][]string
	var strong func(id string)
	strong = func(id string) {
		indices[id], low[id] = index, index
		index++
		stack = append(stack, id)
		onStack[id] = true
		obj, _ := g.Get(id)
		in, _ := obj.(*model.Intention)
		if in != nil {
			for _, r := range in.Serves {
				if _, exists := g.Objects[r.ID]; !exists {
					continue
				}
				if _, seen := indices[r.ID]; !seen {
					strong(r.ID)
					low[id] = min(low[id], low[r.ID])
				} else if onStack[r.ID] {
					low[id] = min(low[id], indices[r.ID])
				}
			}
		}
		if low[id] == indices[id] {
			var comp []string
			for {
				n := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[n] = false
				comp = append(comp, n)
				if n == id {
					break
				}
			}
			self := false
			if in != nil {
				for _, r := range in.Serves {
					if r.ID == id {
						self = true
					}
				}
			}
			if len(comp) > 1 || self {
				out = append(out, comp)
			}
		}
	}
	for _, id := range g.Order {
		if _, ok := g.Objects[id].(*model.Intention); !ok {
			continue
		}
		if _, seen := indices[id]; !seen {
			strong(id)
		}
	}
	return out
}

func fmtTime(t time.Time) string { return t.Format(time.RFC3339) }

func describe(iv temporal.Interval) string {
	return fmt.Sprintf("%s to %s", fmtTime(iv.Start), fmtTime(iv.End))
}

// sameInterval reports whether c carries the interval of the intention it
// names.
func (e Env) sameInterval(c *model.Commitment) bool {
	obj, ok := e.G.Get(c.Intention)
	in, isIn := obj.(*model.Intention)
	if !ok || !isIn || in.Placement == nil {
		return false
	}
	a, b := c.Placement.Bounds(e.Ctx), in.Placement.Bounds(e.Ctx)
	return a.Start.Equal(b.Start) && a.End.Equal(b.End)
}
