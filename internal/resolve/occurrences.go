package resolve

import (
	"sort"
	"time"

	"github.com/nodelogicau/intentions-cli/internal/apperr"
	"github.com/nodelogicau/intentions-cli/internal/model"
	"github.com/nodelogicau/intentions-cli/internal/temporal"
)

// OccurrenceEntry is one occasion a recurring intention's cadence yields.
type OccurrenceEntry struct {
	Recurring  string `json:"recurring"`
	Occurrence string `json:"occurrence"`
	Address    string `json:"address,omitempty"` // what a tool accepts for it, under intentions/0.3
	Title      string `json:"title"`
	Window     string `json:"window"`
	Start      string `json:"start"`
	End        string `json:"end"`
	Instance   string `json:"instance,omitempty"` // the id of the instance standing in for it
	Retired    string `json:"retired,omitempty"`  // the instance's retirement kind
	Placement  string `json:"placement,omitempty"`
	start      time.Time
}

// OccurrencesOptions narrow the listing. From and To are an RFC 3339 instant
// or a calendar expression, whose start and end they take; empty means now
// and the resolver horizon from now.
type OccurrencesOptions struct {
	From, To string
	Only     []string
}

// Occurrences lists what recurring intentions yield over a range, computed
// from each as it stands now, with the instance standing in for an occurrence
// where there is one. It writes nothing. A named recurring intention that
// yields none is returned among the skipped with the reason.
func Occurrences(e Env, opts OccurrencesOptions) ([]OccurrenceEntry, []Skip, temporal.Interval, error) {
	entries, skipped := []OccurrenceEntry{}, []Skip{}
	now := e.now()
	r := temporal.Interval{Start: now, End: temporal.AddDuration(now, e.Horizon)}
	for _, b := range []struct {
		name, text string
		set        func(temporal.Interval) bool
	}{
		{"from", opts.From, func(iv temporal.Interval) bool { r.Start = iv.Start; return !iv.OpenStart }},
		{"to", opts.To, func(iv temporal.Interval) bool { r.End = iv.End; return !iv.OpenEnd }},
	} {
		if b.text == "" {
			continue
		}
		iv, err := rangeBound(e, b.text)
		if err != nil {
			return entries, skipped, r, apperr.Usage("%s: %v", b.name, err)
		}
		if !b.set(iv) {
			return entries, skipped, r, apperr.Usage("%s: %q is open on that side", b.name, b.text)
		}
	}
	if !r.Start.Before(r.End) {
		return entries, skipped, r, apperr.Usage("the range is empty: from %s is not before to %s", r.Start.Format(time.RFC3339), r.End.Format(time.RFC3339))
	}
	only := map[string]bool{}
	for _, id := range opts.Only {
		only[id] = true
	}
	for _, rec := range e.G.Intentions() {
		if !rec.IsRecurring() || rec.InstanceOf() != "" {
			if only[rec.ID] {
				skipped = append(skipped, Skip{Recurring: rec.ID, Reason: "not a recurring intention"})
			}
			continue
		}
		if len(only) > 0 && !only[rec.ID] {
			continue
		}
		reason := ""
		switch {
		case rec.Retired != nil:
			reason = "retired (" + rec.Retired.Kind + ")"
		case rec.HeldAsHabit():
			reason = "held as habit, so it needs no plan; clear habit to plan it again"
		}
		if reason != "" {
			if only[rec.ID] {
				skipped = append(skipped, Skip{Recurring: rec.ID, Reason: reason})
			}
			continue
		}
		days, err := e.G.Yielded(rec, r)
		if err != nil {
			skipped = append(skipped, Skip{Recurring: rec.ID, Reason: err.Error()})
			continue
		}
		for _, o := range days {
			ent := OccurrenceEntry{Recurring: rec.ID, Occurrence: o.Occurrence, Title: o.Title, Window: o.Window.String()}
			if model.Derives(e.G.Format) {
				ent.Address = o.ID
			}
			ivs, err := temporal.Bounds(*o.Window, e.Ctx)
			if err != nil || len(ivs) == 0 {
				continue
			}
			ent.start = ivs[0].Start
			ent.Start, ent.End = ivs[0].Start.Format(time.RFC3339), ivs[len(ivs)-1].End.Format(time.RFC3339)
			if inst := e.G.Instance(rec.ID, o.Occurrence); inst != nil {
				ent.Instance, ent.Title = inst.ID, inst.Title
				if inst.Retired != nil {
					ent.Retired = inst.Retired.Kind
				}
				if inst.Placement != nil {
					ent.Placement = inst.Placement.Start.Raw
				}
			}
			entries = append(entries, ent)
		}
	}
	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if !a.start.Equal(b.start) {
			return a.start.Before(b.start)
		}
		return a.Recurring < b.Recurring
	})
	return entries, skipped, r, nil
}

func rangeBound(e Env, s string) (temporal.Interval, error) {
	if t, err := temporal.ParseTimestamp(s); err == nil {
		return temporal.Interval{Start: t, End: t}, nil
	}
	c, err := temporal.ParseCalendarOrDeixis(s, e.Ctx)
	if err != nil {
		return temporal.Interval{}, err
	}
	ivs, err := temporal.Bounds(temporal.Window{Calendar: &c}, e.Ctx)
	if err != nil {
		return temporal.Interval{}, err
	}
	return ivs[0], nil
}

// OccurrencesResult is the map both front-ends emit.
func OccurrencesResult(entries []OccurrenceEntry, skipped []Skip, r temporal.Interval) map[string]any {
	return map[string]any{"occurrences": entries, "skipped": skipped, "count": len(entries),
		"range": map[string]any{"start": r.Start.Format(time.RFC3339), "end": r.End.Format(time.RFC3339)}}
}
