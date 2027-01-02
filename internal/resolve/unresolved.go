package resolve

import (
	"sort"
	"time"

	"github.com/nodelogicau/intentions-cli/internal/model"
	"github.com/nodelogicau/intentions-cli/internal/store"
	"github.com/nodelogicau/intentions-cli/internal/temporal"
)

// Statuses an unresolved intention can be in.
const (
	StatusReady        = "ready"         // at least one candidate
	StatusBlocked      = "blocked"       // relational target has no placement
	StatusNoCandidates = "no_candidates" // resolvable, but the resolver found nothing
	StatusIncomplete   = "incomplete"    // duration or window missing
	StatusUnresolvable = "unresolvable"  // in a serves cycle
)

// UnresolvedEntry is one intention awaiting a placement and where it stands.
type UnresolvedEntry struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Subject    string `json:"subject"`
	Activity   string `json:"activity,omitempty"`
	Duration   string `json:"duration,omitempty"`
	Window     string `json:"window,omitempty"`
	Status     string `json:"status"`
	Reason     string `json:"reason,omitempty"`
	BlockedOn  string `json:"blocked_on,omitempty"`
	Candidates int    `json:"candidates"`
	BestRank   int    `json:"best_rank,omitempty"`
	Range      string `json:"range,omitempty"`
	Deadline   string `json:"deadline,omitempty"`
	Timestamp  string `json:"timestamp"`
	deadline   time.Time
	timestamp  time.Time
}

// UnresolvedOptions narrow the listing.
type UnresolvedOptions struct {
	Subject string
}

// Unresolved lists every active intention with no placement that could take
// one (not a terminus, not a recurring parent, not one that only holds others
// together), classified by a dry resolution that writes nothing, soonest
// deadline first.
func Unresolved(e Env, opts UnresolvedOptions) ([]UnresolvedEntry, error) {
	entries := []UnresolvedEntry{}
	served := servedEnds(e.G)
	for _, in := range e.G.Intentions() {
		if in.Retired != nil || in.Placement != nil || in.IsRecurring() {
			continue
		}
		if _, dormant := model.Dormant(e.G, in); dormant {
			continue // a habit's instance asks nothing
		}
		if in.Duration == nil && in.Window == nil && len(in.Serves) == 0 {
			continue // a terminus is a sink, never placed
		}
		if in.Duration == nil && in.Window == nil && served[in.ID] && e.InCycle(in.ID) == nil {
			continue // it only holds others together; the plan is in what serves it
		}
		if opts.Subject != "" && in.Subject != opts.Subject {
			continue
		}
		ent := UnresolvedEntry{ID: in.ID, Title: in.Title, Subject: in.Subject, Activity: in.Activity, Timestamp: temporal.FormatTimestamp(in.Timestamp), timestamp: in.Timestamp}
		if in.Duration != nil {
			ent.Duration = in.Duration.Nominal.String()
		}
		if in.Window != nil {
			ent.Window = in.Window.String()
		}
		switch {
		case in.Duration == nil && in.Window == nil && !served[in.ID]:
			ent.Status, ent.Reason = StatusIncomplete, "no duration and no window; one piece of work needs both, but something kept up over time needs neither: leave it, and add what is done for it as its own intention serving it in-order-to"
		case in.Duration == nil && in.Window == nil:
			ent.Status, ent.Reason = StatusIncomplete, "no duration and no window; both are required before resolution"
		case in.Duration == nil:
			ent.Status, ent.Reason = StatusIncomplete, "no duration; a duration is required before resolution"
		case in.Window == nil:
			ent.Status, ent.Reason = StatusIncomplete, "no window; a window is required before resolution"
		default:
			res, err := Resolve(e, in, Options{Limit: 1})
			if err != nil {
				ent.Status, ent.Reason = StatusUnresolvable, err.Error()
				break
			}
			if res.Range != nil {
				ent.Range, ent.Deadline, ent.deadline = res.RangeText, res.Range.End.Format(time.RFC3339), res.Range.End
			}
			ent.Candidates = res.Considered
			switch {
			case res.Considered > 0:
				ent.Status, ent.BestRank = StatusReady, res.Candidates[0].Rank
			case res.Blocked != "":
				ent.Status, ent.BlockedOn, ent.Reason = StatusBlocked, res.Blocked, res.Reason
			default:
				ent.Status, ent.Reason = StatusNoCandidates, res.Reason
			}
		}
		entries = append(entries, ent)
	}
	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		switch {
		case a.deadline.IsZero() != b.deadline.IsZero():
			return !a.deadline.IsZero()
		case !a.deadline.IsZero() && !a.deadline.Equal(b.deadline):
			return a.deadline.Before(b.deadline)
		case !a.timestamp.Equal(b.timestamp):
			return a.timestamp.Before(b.timestamp)
		}
		return a.ID < b.ID
	})
	return entries, nil
}

// servedEnds returns the ids that an unretired intention serves in-order-to,
// following an end retired as superseded to what replaced it, as the
// grounding walk does.
func servedEnds(g *store.Graph) map[string]bool {
	served := map[string]bool{}
	for _, in := range g.Intentions() {
		if in.Retired != nil {
			continue
		}
		seen := map[string]bool{}
		var mark func(id string)
		mark = func(id string) {
			if seen[id] {
				return
			}
			seen[id] = true
			obj, _ := g.Get(id)
			if end, ok := obj.(*model.Intention); ok && end.Retired != nil && end.Retired.Kind == "superseded" {
				for _, next := range end.Retired.Successors() {
					mark(next)
				}
				return
			}
			served[id] = true
		}
		for _, r := range in.Serves {
			if r.Role == model.RoleInOrderTo {
				mark(r.ID)
			}
		}
	}
	return served
}

// UnresolvedResult is the map both front-ends emit.
func UnresolvedResult(entries []UnresolvedEntry) map[string]any {
	counts := map[string]int{}
	for _, e := range entries {
		counts[e.Status]++
	}
	return map[string]any{"entries": entries, "count": len(entries), "counts": counts}
}
