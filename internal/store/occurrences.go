package store

import (
	"fmt"
	"sort"
	"time"

	"github.com/nodelogicau/intentions-cli/internal/apperr"
	"github.com/nodelogicau/intentions-cli/internal/model"
	"github.com/nodelogicau/intentions-cli/internal/temporal"
)

// days expands rec's cadence over the local days that [from, to) touches. An
// open end is bounded by the rule's own window.
func (g *Graph) days(rec *model.Intention, r temporal.Interval) ([]temporal.Granule, error) {
	if rec.Cadence == nil || rec.Window == nil || rec.Window.Calendar == nil {
		return nil, fmt.Errorf("%s has no calendar anchor to expand within", rec.ID)
	}
	if rec.Window.Calendar.OpenStart() {
		return nil, fmt.Errorf("%s has no start, so its occurrences would depend on when they are computed; give its window a start date", rec.ID)
	}
	ctx := g.Ctx
	ctx.Horizon = &r
	return temporal.Expand(*rec.Cadence, *rec.Window, ctx)
}

// Yields reports whether rec's cadence yields day.
func (g *Graph) Yields(rec *model.Intention, day temporal.Granule) bool {
	iv, ok := g.bounds(model.Derive(rec, day), true)
	if !ok {
		return false
	}
	ds, err := g.days(rec, iv)
	if err != nil {
		return false
	}
	for _, d := range ds {
		if d.String() == day.String() {
			return true
		}
	}
	return false
}

// bounds is the span an occurrence's window covers; dayOnly ignores its clock.
func (g *Graph) bounds(o *model.Intention, dayOnly bool) (temporal.Interval, bool) {
	if o.Window == nil || o.Window.Calendar == nil {
		return temporal.Interval{}, false
	}
	w := temporal.Window{Calendar: o.Window.Calendar}
	if !dayOnly {
		w.Clock = o.Window.Clock
	}
	ivs, err := temporal.Bounds(w, g.Ctx)
	if err != nil || len(ivs) == 0 || ivs[0].OpenStart || ivs[len(ivs)-1].OpenEnd {
		return temporal.Interval{}, false
	}
	return temporal.Interval{Start: ivs[0].Start, End: ivs[len(ivs)-1].End}, true
}

// Instance finds the instance standing in for an occurrence: the unretired
// one where there is one.
func (g *Graph) Instance(recurring, occurrence string) *model.Intention {
	var found *model.Intention
	for _, in := range g.Instances(recurring) {
		if in.Occurrence != occurrence || in.IsDerived() {
			continue
		}
		if in.Retired == nil {
			return in
		}
		found = in
	}
	return found
}

// Occurrence returns what an occurrence address names: the instance standing
// in for it where one exists, else the occurrence computed from the cadence.
// It refuses a day the cadence does not yield, and any day of a habit or of a
// retired recurring intention.
func (g *Graph) Occurrence(address string) (*model.Intention, error) {
	recID, occ, ok := model.SplitAddress(address)
	if !ok {
		return nil, apperr.NotFound("%q is not an identifier", address)
	}
	if !model.Derives(g.Format) {
		return nil, apperr.Refused("%s is an occurrence address, which needs %s; this workspace is %s, where an occurrence is written by `generate` and has an id", address, model.Format03, g.Format)
	}
	obj, ok := g.Get(recID)
	if !ok {
		return nil, apperr.NotFound("%s does not exist", recID)
	}
	rec, ok := obj.(*model.Intention)
	if !ok || !rec.IsRecurring() {
		return nil, apperr.Refused("%s is not a recurring intention and has no occurrences", recID)
	}
	if in := g.Instance(recID, occ); in != nil {
		return in, nil
	}
	if rec.Retired != nil {
		return nil, apperr.Refused("%s is retired (%s) and has no occurrences", recID, rec.Retired.Kind)
	}
	if rec.HeldAsHabit() {
		return nil, apperr.Refused("%s is held as habit, so it needs no plan and has no occurrences; the person clears it with `intentions intention edit %s --clear-habit` to plan it again", recID, recID)
	}
	if rec.Window == nil || rec.Window.Calendar == nil || rec.Window.Calendar.OpenStart() {
		return nil, apperr.Refused("%s has no start, so its occurrences would depend on when they are computed; give its window a start date", recID)
	}
	day, err := temporal.ParseGranule(occ)
	if err != nil {
		return nil, apperr.Usage("%s: %v", address, err)
	}
	if !g.Yields(rec, day) {
		return nil, apperr.Refused("%s does not fall on %s: its cadence is %s over %s", recID, occ, rec.Cadence, rec.Window.Calendar)
	}
	return model.Derive(rec, day), nil
}

// Yielded computes every occurrence of rec whose window meets r, whether or
// not an instance stands in for it.
func (g *Graph) Yielded(rec *model.Intention, r temporal.Interval) ([]*model.Intention, error) {
	// A clock anchor may run past midnight, so yesterday's occurrence can
	// still be open: look a day back and keep what meets the range.
	wide := r
	if !wide.OpenStart {
		wide.Start = wide.Start.AddDate(0, 0, -1)
	}
	ds, err := g.days(rec, wide)
	if err != nil {
		return nil, err
	}
	var out []*model.Intention
	for _, d := range ds {
		if o := model.Derive(rec, d); g.meets(o, r) {
			out = append(out, o)
		}
	}
	return out, nil
}

// derives reports whether rec has occurrences in view: a habit and a retired
// recurring intention have none, and an instance is not itself expanded.
func derives(rec *model.Intention) bool {
	return rec.IsRecurring() && rec.Retired == nil && !rec.HeldAsHabit() && rec.InstanceOf() == ""
}

// meets reports whether an occurrence's window ends after r starts and starts
// before r ends.
func (g *Graph) meets(o *model.Intention, r temporal.Interval) bool {
	iv, ok := g.bounds(o, false)
	return ok && (r.OpenStart || iv.End.After(r.Start)) && (r.OpenEnd || iv.Start.Before(r.End))
}

// View puts the occurrences in view into the graph, under their addresses:
// those whose window ends after now and starts within the horizon. What reads
// the graph afterwards sees them as unplaced tentative intentions. Under a
// format that writes its instances it does nothing.
func (g *Graph) View(now time.Time, horizon temporal.Duration) {
	if !model.Derives(g.Format) {
		return
	}
	r := temporal.Interval{Start: now, End: temporal.AddDuration(now, horizon)}
	added := false
	taken := map[string]bool{}
	for _, in := range g.Intentions() {
		if in.Occurrence != "" {
			taken[model.Address(in.InstanceOf(), in.Occurrence)] = true
		}
	}
	for _, rec := range g.Intentions() {
		if !derives(rec) {
			continue
		}
		os, err := g.Yielded(rec, r)
		if err != nil {
			continue // no start: an error validation reports, and no view
		}
		for _, o := range os {
			if !taken[o.ID] {
				g.Objects[o.ID] = o
				g.Order = append(g.Order, o.ID)
				added = true
			}
		}
	}
	if added {
		sort.Strings(g.Order)
		g.index()
	}
}

// act is who is writing and when, which an instance written by the act
// carries.
type act struct {
	src model.Source
	at  time.Time
}

// ActingAs names the act the graph is being read for. Every verb that may
// write an instance calls it before it takes references from its input.
func (g *Graph) ActingAs(src model.Source, at time.Time) { g.act = act{src, at} }

// Refer returns the id a reference to target must carry. For an occurrence
// address that is the id of its instance, which is minted and queued here and
// written by WritePending with the object that refers to it, so a refused
// write leaves nothing. Any other target is returned as it is.
func (g *Graph) Refer(target string) (string, error) {
	if _, _, ok := model.SplitAddress(target); !ok {
		return target, nil
	}
	in, err := g.Occurrence(target)
	if err != nil {
		return "", err
	}
	if in.IsDerived() {
		in = model.Materialised(in, g.act.src, g.act.at)
		g.Add(in)
		g.pending = append(g.pending, in)
	}
	return in.ID, nil
}

// Materialise turns the state an act proposes for a derived occurrence into
// the instance to write, and returns the address it was named by. An
// intention with a file is left as it is and the address is empty.
func (g *Graph) Materialise(o *model.Intention) (string, error) {
	if !o.IsDerived() {
		return "", nil
	}
	address := o.ID
	for _, p := range g.pending {
		if model.Address(p.InstanceOf(), p.Occurrence) == address {
			return "", apperr.Refused("%s cannot refer to itself", address)
		}
	}
	*o = *model.Materialised(o, g.act.src, g.act.at)
	return address, nil
}

// WritePending writes the instances Refer queued.
func (w *Workspace) WritePending(g *Graph) error {
	for _, in := range g.pending {
		if ps := model.Check(in); len(ps) > 0 {
			return ps
		}
	}
	for len(g.pending) > 0 {
		if err := w.WriteObject(g.pending[0]); err != nil {
			return err
		}
		g.pending = g.pending[1:]
	}
	return nil
}
