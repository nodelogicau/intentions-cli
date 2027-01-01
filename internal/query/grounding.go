package query

import (
	"fmt"
	"sort"
	"strings"

	"github.com/nodelogicau/intentions-cli/internal/model"
	"github.com/nodelogicau/intentions-cli/internal/store"
)

// overlay answers Get for one object with the proposed state and delegates
// everything else to the loaded graph, so a write can be checked as the
// workspace will stand once it lands.
type overlay struct {
	*store.Graph
	obj model.Object
}

func (o overlay) Get(id string) (model.Object, bool) {
	if id == o.obj.GetID() {
		return o.obj, true
	}
	return o.Graph.Get(id)
}

// WriteFindings reports what validate would say about o once it is written
// into g: an unserved warning when it reaches no firm terminus of its own
// subject, a draft info finding when it is a tentative terminus, a
// split_terminus info finding for each split its serves reach, and a
// hold_imported warning for each unretired commitment sharing its hold link.
// Nil when nothing warrants a finding, so a result can omit the key.
func WriteFindings(g *store.Graph, o *model.Intention) []Finding {
	if o.Retired != nil {
		return nil
	}
	out := SharedHolds(g, o)
	out = append(out, Splits(overlay{g, o}, o)...)
	if o.IsTerminus() {
		if o.Stability != "firm" {
			out = append(out, Finding{Severity: SeverityInfo, Code: "draft_terminus", ID: o.ID, Message: draftMessage(o.ID)})
		}
		return out
	}
	var termini []string
	for _, id := range model.FirmTermini(g.Intentions(), o.Subject) {
		if id != o.ID {
			termini = append(termini, id)
		}
	}
	if msg := model.Unserved(overlay{g, o}, o, termini); msg != "" {
		out = append(out, Finding{Severity: UnservedSeverity(g.Format), Code: "unserved", ID: o.ID, Message: msg})
	}
	return out
}

// UnservedSeverity is the level an unserved intention is reported at: a
// warning under intentions/0.1, so workspaces written before the rule keep
// validating, and an error under intentions/0.2, where the write is refused.
func UnservedSeverity(format string) string {
	if format == model.Format01 {
		return SeverityWarning
	}
	return SeverityError
}

// RefuseUnserved returns the refusal a write must make when the object it
// would write is unserved and the workspace is intentions/0.2, or nil.
func RefuseUnserved(g *store.Graph, o *model.Intention) error {
	if g.Format == model.Format01 {
		return nil
	}
	for _, f := range WriteFindings(g, o) {
		if f.Code == "unserved" {
			return &model.Refusal{Rule: "unserved", Message: f.Message + " (from " + model.Format02 + " on an unserved intention is refused; a 0.1 workspace only warns)"}
		}
	}
	return nil
}

func draftMessage(id string) string {
	return fmt.Sprintf("a draft terminus: it grounds nothing until the person firms it with `intentions intention firm %s` (an author, no harness)", id)
}

// RefuseRetirement returns the refusal a retirement of terminus o by r must
// make, or nil; anything but a terminus passes. A firm terminus is the
// person's to retire, and a harness may withdraw only a draft it wrote
// itself. Under either format version, no retirement may leave an intention
// that is served now with no firm terminus: the message names those
// intentions and the two ways out, withdrawing the terminus by setting it
// tentative or superseding it with a firm one. edit is how the front end
// spells setting it tentative.
func RefuseRetirement(g *store.Graph, o *model.Intention, r model.Retired, edit string) error {
	if !o.IsTerminus() {
		return nil
	}
	if r.Source.Harness != "" && (o.Stability == "firm" || o.Source.Harness == "") {
		why := "it is firm"
		if o.Stability != "firm" {
			why = "the person wrote it"
		}
		return &model.Refusal{Rule: "harness_retire", Message: fmt.Sprintf("%s is a terminus and %s, so retiring it is the person's act (an author, no harness); a harness may retire only a tentative terminus it drafted itself", o.ID, why)}
	}
	after := *o
	after.Retired = &r
	var lost []string
	for _, in := range g.Intentions() {
		if in.Retired != nil || in.IsTerminus() || in.Subject != o.Subject {
			continue
		}
		if model.Grounding(g, in).Kind == model.Served && model.Grounding(overlay{g, &after}, in).Kind != model.Served {
			lost = append(lost, in.ID)
		}
	}
	if len(lost) == 0 {
		return nil
	}
	sort.Strings(lost)
	successor := "a firm terminus of the subject"
	for _, id := range model.FirmTermini(g.Intentions(), o.Subject) {
		if id != o.ID {
			successor = id
			break
		}
	}
	return &model.Refusal{Rule: "ungrounds", Message: fmt.Sprintf("retiring %s would leave %s with no firm terminus of %s; to withdraw the reason, set it tentative (%s), or to replace or refine it, retire it as superseded by one or more termini of the subject, at least one of them firm, such as %s", o.ID, strings.Join(lost, ", "), o.Subject, edit, successor)}
}

// SharedHolds reports one hold_imported warning for each unretired commitment
// carrying the same calendar hold link as in, in commitment id order: most
// often the intention's own hold, imported before import recognised it. Only
// the person can tell, so the message offers both fixes; a retired intention
// cannot be edited, so for one it offers only the cancel.
func SharedHolds(g *store.Graph, in *model.Intention) []Finding {
	if in.External == nil {
		return nil
	}
	var out []Finding
	for _, c := range g.Commitments() {
		if c.Retired != nil || c.External == nil || *c.External != *in.External {
			continue
		}
		msg := fmt.Sprintf("shares the hold %s:%s with unretired commitment %s; if %s is this intention's own hold imported before it was recognised, cancel it (intentions commitment cancel %s)", in.External.System, in.External.UID, c.ID, c.ID, c.ID)
		if in.Retired == nil {
			msg += fmt.Sprintf("; if it is a real event that shares the UID, clear the link (intentions intention edit %s --clear-external)", in.ID)
		}
		out = append(out, Finding{Severity: SeverityWarning, Code: "hold_imported", ID: in.ID, Message: msg})
	}
	return out
}

// split is one split_terminus finding with the terminus it names.
type split struct {
	terminus string
	finding  Finding
}

// splitsOf follows the supersession chain from each serves target of in,
// through single successors, and stops at the first intention superseded by
// a list: that split leaves undecided which successor the entry is for. One
// finding per split terminus, in serves order. A retired intention raises
// nothing.
func splitsOf(g model.Graph, in *model.Intention) []split {
	if in.Retired != nil {
		return nil
	}
	var out []split
	reported := map[string]bool{}
	for _, r := range in.Serves {
		seen := map[string]bool{}
		id := r.ID
		for !seen[id] {
			seen[id] = true
			obj, ok := g.Get(id)
			t, isIntention := obj.(*model.Intention)
			if !ok || !isIntention || t.Retired == nil || t.Retired.Kind != "superseded" {
				break
			}
			if list := t.Retired.SupersededByList; list != nil {
				if !reported[t.ID] {
					reported[t.ID] = true
					via := ""
					if t.ID != r.ID {
						via = fmt.Sprintf(", which reaches %s through supersession", t.ID)
					}
					out = append(out, split{t.ID, Finding{Severity: SeverityInfo, Code: "split_terminus", ID: in.ID, Message: fmt.Sprintf(
						"serves %s%s; %s was refined into %s, so which of them %s is for is undecided; ask the person and re-point the serves entry to the successor or successors it is for (`intentions intention edit %s --serves <id>:%s`)",
						r.ID, via, t.ID, strings.Join(list, " and "), in.ID, in.ID, r.Role)}})
				}
				break
			}
			id = t.Retired.SupersededBy
		}
	}
	return out
}

// Splits reports the split_terminus findings for in.
func Splits(g model.Graph, in *model.Intention) []Finding {
	var out []Finding
	for _, s := range splitsOf(g, in) {
		out = append(out, s.finding)
	}
	return out
}

// SplitFindings reports, for every unretired intention resting on terminus
// id once it is split, its split_terminus finding naming id: what a split's
// result carries, so the harness can ask about each dependent at once.
func SplitFindings(g model.Graph, intentions []*model.Intention, id string) []Finding {
	var out []Finding
	for _, in := range intentions {
		for _, s := range splitsOf(g, in) {
			if s.terminus == id {
				out = append(out, s.finding)
			}
		}
	}
	return out
}

// SplitResult is SplitFindings for terminus o as just retired, checked as the
// workspace stands once the retirement lands.
func SplitResult(g *store.Graph, o *model.Intention) []Finding {
	return SplitFindings(overlay{g, o}, g.Intentions(), o.ID)
}
