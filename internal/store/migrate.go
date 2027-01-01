package store

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/nodelogicau/intentions-cli/internal/apperr"
	"github.com/nodelogicau/intentions-cli/internal/model"
	"github.com/nodelogicau/intentions-cli/internal/projection"
	"github.com/nodelogicau/intentions-cli/internal/temporal"
)

// ObjectChange is one object a migration rewrites: its version before and
// after, and whether its file changes at all.
type ObjectChange struct {
	ID            string `json:"id"`
	Type          string `json:"type"`
	VersionBefore string `json:"version_before"`
	VersionAfter  string `json:"version_after"`
	Rewritten     bool   `json:"rewritten"`
}

// AckChange is one acknowledgement whose counterpart_version a migration
// carries across, so that nothing lapses for a change of shape.
type AckChange struct {
	ID          string `json:"id"`
	Counterpart string `json:"counterpart"`
	Before      string `json:"before"`
	After       string `json:"after"`
}

// Plan is what a migration would do, or did.
type Plan struct {
	FormatBefore     string         `json:"format_before"`
	FormatAfter      string         `json:"format_after"`
	Unserved         []string       `json:"unserved,omitempty"`
	Objects          []ObjectChange `json:"objects"`
	Acknowledgements []AckChange    `json:"acknowledgements"`
	// Pruned are the instances that say nothing beyond their rule, listed
	// when asked for and deleted when applied. Kept counts the instances that
	// stay.
	Pruned []PrunedInstance `json:"pruned"`
	Kept   int              `json:"instances_kept"`
	// Moved are the files that go to the path their id derives.
	Moved []Move `json:"moved"`
	// VersionControlled says whether a deletion could be undone with git.
	VersionControlled bool `json:"version_controlled"`
	Applied           bool `json:"applied"`
}

// PrunedInstance is an instance deleted by migration on request.
type PrunedInstance struct {
	ID         string `json:"id"`
	Recurring  string `json:"recurring"`
	Occurrence string `json:"occurrence"`
	Title      string `json:"title"`
	Path       string `json:"path"`
}

// Move is one file's move to its month directory.
type Move struct {
	ID   string `json:"id"`
	From string `json:"from"`
	To   string `json:"to"`
}

// MigrateOptions tune a migration.
type MigrateOptions struct {
	Check bool // report and write nothing
	Prune bool // also delete instances that say nothing beyond their rule
	// Listed, when set, is called with the instances about to be deleted,
	// before any is. An error stops the migration with nothing written.
	Listed func(Plan) error
}

// Nothing reports whether the plan changes nothing.
func (p Plan) Nothing() bool {
	return p.FormatBefore == p.FormatAfter && len(p.Moved) == 0 && len(p.Pruned) == 0
}

// Rewritten counts the objects whose file changes.
func (p Plan) Rewritten() int {
	n := 0
	for _, o := range p.Objects {
		if o.Rewritten {
			n++
		}
	}
	return n
}

// Migrate moves the workspace to intentions/0.3, the person's act, passing
// through intentions/0.2 where it starts from 0.1.
//
// From 0.1 it refuses while any intention is unserved under the 0.2 rule,
// naming them. Otherwise every object is re-projected and re-encoded under
// 0.2, every acknowledgement whose counterpart_version equalled its
// counterpart's version before the migration is carried to the new one, the
// index is rebuilt, and format is rewritten, which completes that step.
//
// From 0.2 no content changes. It refuses, writing nothing, while an
// unretired recurring intention has no start, an id yields no month, or a
// target path holds different content. Otherwise, in order: instances that
// say nothing beyond their rule are deleted, if asked for; each file moves to
// its month directory; format is rewritten; and the index is rebuilt. An
// interruption leaves a 0.2 workspace with some files moved, which the next
// run reads in both places and finishes. On a 0.3 workspace it moves
// misplaced files only.
//
// Every refusal is found before the first write. With Check nothing is
// written and the plan is returned.
func (w *Workspace) Migrate(opts MigrateOptions) (Plan, error) {
	plan := Plan{FormatBefore: w.Config.Format, FormatAfter: model.Format03, Objects: []ObjectChange{}, Acknowledgements: []AckChange{},
		Pruned: []PrunedInstance{}, Moved: []Move{}, VersionControlled: w.versionControlled()}
	if !model.KnownFormat(w.Config.Format) {
		return plan, apperr.Refused("%s is %s, which this binary does not migrate", ConfigFile, w.Config.Format)
	}
	if opts.Prune && plan.FormatBefore == model.Format03 {
		return plan, apperr.Refused("pruning is part of moving a workspace to %s, and this one is there; its instances were each written by an act", model.Format03)
	}
	// The layout conditions first, so that a 0.1 workspace is not left half
	// way by one of them.
	g, err := w.loadAs(model.Format03)
	if err != nil {
		return plan, err
	}
	if err := w.planLayout(g, &plan, opts.Prune); err != nil {
		return plan, err
	}
	if plan.FormatBefore == model.Format01 {
		if err := w.migrate02(&plan, true); err != nil {
			return plan, err
		}
	}
	if opts.Check || plan.Nothing() {
		return plan, nil
	}
	if len(plan.Pruned) > 0 && opts.Listed != nil {
		if err := opts.Listed(plan); err != nil {
			return plan, err
		}
	}
	if plan.FormatBefore == model.Format01 {
		if err := w.migrate02(&plan, false); err != nil {
			return plan, err
		}
	}
	for _, p := range plan.Pruned {
		if err := os.Remove(filepath.Join(w.Root, filepath.FromSlash(p.Path))); err != nil {
			return plan, err
		}
	}
	for _, m := range plan.Moved {
		from, to := filepath.Join(w.Root, filepath.FromSlash(m.From)), filepath.Join(w.Root, filepath.FromSlash(m.To))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return plan, err
		}
		if err := os.Rename(from, to); err != nil {
			return plan, err
		}
	}
	if w.Config.Format != model.Format03 {
		w.Config.Format = model.Format03
		if err := w.WriteConfig(); err != nil {
			return plan, err
		}
	}
	after, err := w.Load()
	if err != nil {
		return plan, err
	}
	if err := w.WriteIndex(Rebuild(after)); err != nil {
		return plan, err
	}
	plan.Applied = true
	return plan, nil
}

// planLayout finds what moving to the 0.3 layout would do and every reason
// it cannot. g was loaded under 0.3, which reads a file wherever it is.
func (w *Workspace) planLayout(g *Graph, plan *Plan, prune bool) error {
	if len(g.Unreadable) > 0 {
		return apperr.Refused("%s cannot be read: %s; fix the file before migrating", g.Unreadable[0].Path, g.Unreadable[0].Err)
	}
	var open, noMonth, clash []string
	for _, in := range g.Intentions() {
		if in.IsRecurring() && in.Retired == nil && in.Window != nil && in.Window.Calendar != nil && in.Window.Calendar.OpenStart() {
			open = append(open, in.ID)
		}
	}
	pruned := map[string]bool{}
	for _, in := range g.Intentions() {
		if in.InstanceOf() == "" || in.Occurrence == "" {
			continue
		}
		if prune && g.untouched(in) {
			pruned[in.ID] = true
			plan.Pruned = append(plan.Pruned, PrunedInstance{ID: in.ID, Recurring: in.InstanceOf(), Occurrence: in.Occurrence, Title: in.Title, Path: g.Loaded[in.ID].Path})
			continue
		}
		plan.Kept++
	}
	for _, m := range g.Misplaced {
		if m.Want == "" {
			noMonth = append(noMonth, m.Path)
			continue
		}
		if pruned[m.ID] && m.Used {
			continue
		}
		same, exists, err := w.sameContent(m.Path, m.Want)
		if err != nil {
			return err
		}
		if exists && !same {
			clash = append(clash, m.Path+" and "+m.Want)
			continue
		}
		plan.Moved = append(plan.Moved, Move{ID: m.ID, From: m.Path, To: m.Want})
	}
	var why []string
	if len(open) > 0 {
		why = append(why, fmt.Sprintf("%d recurring intention(s) have no start, so their occurrences would depend on when they are computed: %s. Give each window a start date (`intentions intention edit <id> --calendar 2026-09-19/..`)", len(open), strings.Join(open, ", ")))
	}
	if len(noMonth) > 0 {
		why = append(why, fmt.Sprintf("%d file(s) have an id that is not a UUIDv7 and yields no month: %s", len(noMonth), strings.Join(noMonth, ", ")))
	}
	if len(clash) > 0 {
		why = append(why, fmt.Sprintf("%d object(s) have two files with different content: %s. Keep one of each", len(clash), strings.Join(clash, "; ")))
	}
	if len(why) > 0 {
		return apperr.Refused("cannot move to %s: %s", model.Format03, strings.Join(why, "; "))
	}
	return nil
}

// untouched reports whether an instance says nothing beyond its rule, so that
// deleting it brings back the same occurrence, computed.
func (g *Graph) untouched(in *model.Intention) bool {
	if in.Retired != nil || in.Placement != nil || in.External != nil || len(in.Acknowledgements) > 0 || len(g.Referrers(in.ID)) > 0 {
		return false
	}
	if ld := g.Loaded[in.ID]; ld == nil || len(ld.Problems) > 0 || ld.FileID != in.ID {
		return false
	}
	for _, m := range g.Misplaced {
		if m.ID == in.ID && !m.Used {
			return false // a second copy would bring it back
		}
	}
	obj, ok := g.Get(in.InstanceOf())
	rec, isIntention := obj.(*model.Intention)
	if !ok || !isIntention || !rec.IsRecurring() || rec.Retired != nil {
		return false
	}
	day, err := temporal.ParseGranule(in.Occurrence)
	if err != nil || !g.Yields(rec, day) {
		return false
	}
	for _, id := range g.Order {
		switch o := g.Objects[id].(type) {
		case *model.Intention:
			if acknowledges(o.Acknowledgements, in.ID) {
				return false
			}
			// A retired twin would keep the occurrence skipped once this one
			// went, which is not what this one says.
			if o.Retired != nil && o.Occurrence == in.Occurrence && o.InstanceOf() == rec.ID {
				return false
			}
		case *model.Commitment:
			if acknowledges(o.Acknowledgements, in.ID) {
				return false
			}
		}
	}
	want := model.Derive(rec, day)
	want.ID, want.Version, want.Source, want.Timestamp = in.ID, in.Version, in.Source, in.Timestamp
	a, err1 := model.Encode(want)
	b, err2 := model.Encode(in)
	return err1 == nil && err2 == nil && string(a) == string(b)
}

func acknowledges(acks []model.Acknowledgement, id string) bool {
	for _, a := range acks {
		if a.Counterpart == id {
			return true
		}
	}
	return false
}

func (w *Workspace) sameContent(a, b string) (same, exists bool, err error) {
	y, err := os.ReadFile(filepath.Join(w.Root, filepath.FromSlash(b)))
	if os.IsNotExist(err) {
		return false, false, nil
	}
	if err != nil {
		return false, true, err
	}
	x, err := os.ReadFile(filepath.Join(w.Root, filepath.FromSlash(a)))
	return err == nil && string(x) == string(y), true, err
}

// versionControlled reports whether the workspace is inside a git work tree.
func (w *Workspace) versionControlled() bool {
	dir, err := filepath.Abs(w.Root)
	if err != nil {
		return false
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return true
		}
		up := filepath.Dir(dir)
		if up == dir {
			return false
		}
		dir = up
	}
}

// migrate02 moves the workspace from intentions/0.1 to intentions/0.2,
// filling in the plan; with check set it writes nothing. format is written
// last, so an interruption leaves a 0.1 workspace the next run finishes.
func (w *Workspace) migrate02(plan *Plan, check bool) error {
	plan.Unserved, plan.Objects, plan.Acknowledgements = nil, []ObjectChange{}, []AckChange{}
	g, err := w.Load()
	if err != nil {
		return err
	}
	if len(g.Unreadable) > 0 {
		return apperr.Refused("%s cannot be read: %s; fix the file before migrating", g.Unreadable[0].Path, g.Unreadable[0].Err)
	}
	// The 0.2 rule: every intention reaches a firm terminus. Migration is
	// refused while any does not, so the walk-up comes first.
	termini := map[string][]string{}
	for _, in := range g.Intentions() {
		if in.Retired != nil || in.IsTerminus() {
			continue
		}
		if _, ok := termini[in.Subject]; !ok {
			termini[in.Subject] = model.FirmTermini(g.Intentions(), in.Subject)
		}
		if msg := model.Unserved(g, in, termini[in.Subject]); msg != "" {
			plan.Unserved = append(plan.Unserved, in.ID)
		}
	}
	sort.Strings(plan.Unserved)
	if len(plan.Unserved) > 0 {
		return apperr.Refused("%d intention(s) reach no firm terminus, which %s refuses: %s. Walk them up first (`intentions validate` names the fix for each), then migrate", len(plan.Unserved), model.Format02, strings.Join(plan.Unserved, ", "))
	}
	// Versions before, bytes before; then everything under 0.2.
	before := map[string]string{}
	bytesBefore := map[string][]byte{}
	for _, id := range g.Order {
		obj := g.Objects[id]
		before[id] = projection.MustVersion(obj)
		bytesBefore[id], _ = model.Encode(obj)
		obj.SetFormat(model.Format02)
	}
	after := map[string]string{}
	for _, id := range g.Order {
		after[id] = projection.MustVersion(g.Objects[id])
	}
	carry := func(id string, acks []model.Acknowledgement) {
		for i := range acks {
			a := &acks[i]
			if a.Counterpart == "" || a.CounterpartVersion == "" {
				continue
			}
			if a.CounterpartVersion == before[a.Counterpart] && before[a.Counterpart] != after[a.Counterpart] {
				plan.Acknowledgements = append(plan.Acknowledgements, AckChange{ID: id, Counterpart: a.Counterpart, Before: a.CounterpartVersion, After: after[a.Counterpart]})
				a.CounterpartVersion = after[a.Counterpart]
			}
		}
	}
	for _, id := range g.Order {
		switch o := g.Objects[id].(type) {
		case *model.Intention:
			carry(id, o.Acknowledgements)
		case *model.Commitment:
			carry(id, o.Acknowledgements)
		}
	}
	for _, id := range g.Order {
		obj := g.Objects[id]
		obj.SetVersion(after[id])
		data, err := model.Encode(obj)
		if err != nil {
			return err
		}
		plan.Objects = append(plan.Objects, ObjectChange{ID: id, Type: string(obj.GetType()), VersionBefore: before[id], VersionAfter: after[id], Rewritten: string(data) != string(bytesBefore[id])})
	}
	if check {
		return nil
	}
	// Write: objects under 0.2, the index, and format last.
	w.Config.Format = model.Format02
	g.Format = model.Format02
	for _, c := range plan.Objects {
		if !c.Rewritten {
			continue
		}
		obj := g.Objects[c.ID]
		data, err := model.Encode(obj)
		if err != nil {
			return err
		}
		if err := atomicWrite(w.Path(obj.GetType(), obj.GetID()), data); err != nil {
			return err
		}
	}
	if err := w.WriteIndex(Rebuild(g)); err != nil {
		return err
	}
	if err := w.WriteConfig(); err != nil {
		return err
	}
	return nil
}

// WriteConfig writes intentions.yaml from the in-memory configuration,
// preserving keys this implementation does not know.
func (w *Workspace) WriteConfig() error {
	data, err := w.Config.Marshal()
	if err != nil {
		return err
	}
	return atomicWrite(filepath.Join(w.Root, ConfigFile), data)
}

// String summarises the plan for text output.
func (p Plan) String() string {
	var b strings.Builder
	if p.Nothing() {
		fmt.Fprintf(&b, "already %s; nothing to do\n", p.FormatAfter)
		return b.String()
	}
	rewrote, moved, deleted := "would rewrite", "would move", "would delete"
	if p.Applied {
		rewrote, moved, deleted = "rewrote", "moved", "deleted"
	}
	fmt.Fprintf(&b, "%s -> %s: %s %d of %d object files, carried %d acknowledgement(s) across\n", p.FormatBefore, p.FormatAfter, rewrote, p.Rewritten(), len(p.Objects), len(p.Acknowledgements))
	fmt.Fprintf(&b, "%s %d file(s) to the month of their id\n", moved, len(p.Moved))
	if len(p.Pruned) > 0 {
		fmt.Fprintf(&b, "%s %d instance(s) that say nothing beyond their rule; %d kept\n", deleted, len(p.Pruned), p.Kept)
		b.WriteString(p.PruneList())
	}
	for _, o := range p.Objects {
		if o.Rewritten {
			fmt.Fprintf(&b, "  %s  %s -> %s\n", o.ID, short(o.VersionBefore), short(o.VersionAfter))
		}
	}
	for _, a := range p.Acknowledgements {
		fmt.Fprintf(&b, "  %s acknowledges %s  %s -> %s\n", a.ID, a.Counterpart, short(a.Before), short(a.After))
	}
	return b.String()
}

// PruneList names the instances a pruning migration deletes, and says so
// when nothing could bring them back.
func (p Plan) PruneList() string {
	var b strings.Builder
	for _, x := range p.Pruned {
		fmt.Fprintf(&b, "  delete %s  %s  %s\n", x.ID, x.Occurrence, x.Title)
	}
	if !p.VersionControlled {
		b.WriteString("  this workspace is not under version control, so a deleted file cannot be brought back; its occurrence is computed from the cadence\n")
	}
	return b.String()
}

func short(v string) string {
	if len(v) > 19 {
		return v[:19] + "…"
	}
	return v
}
