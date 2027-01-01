package model

import (
	"regexp"
	"strings"
	"time"

	"github.com/nodelogicau/intentions-cli/internal/temporal"
)

// addressPattern is an occurrence address: a recurring intention's id, an @,
// and the day its cadence yields. An address names an occurrence that has no
// file. It is a parameter and never appears in one.
var addressPattern = regexp.MustCompile(`^(int_[A-Za-z0-9-]+)@(\d{4}-\d{2}-\d{2})$`)

// Address returns the address of a recurring intention's occurrence.
func Address(recurring, occurrence string) string { return recurring + "@" + occurrence }

// SplitAddress splits an occurrence address; ok is false for anything else.
func SplitAddress(s string) (recurring, occurrence string, ok bool) {
	m := addressPattern.FindStringSubmatch(s)
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}

// IsDerived reports whether the intention is an occurrence computed from its
// recurring intention's cadence, with an address in place of an id and no
// file.
func (o *Intention) IsDerived() bool { return strings.Contains(o.ID, "@") }

// Derive computes the occurrence of rec on day: the day as its calendar
// anchor, rec's clock, and rec's subject, prose, duration, activity, parties
// and location. Its id is its address.
func Derive(rec *Intention, day temporal.Granule) *Intention {
	d := day
	w := &temporal.Window{Calendar: &temporal.Calendar{Start: &d, End: &d}}
	if rec.Window != nil && rec.Window.Clock != nil {
		c := *rec.Window.Clock
		w.Clock = &c
	}
	o := &Intention{
		ID: Address(rec.ID, day.String()), Subject: rec.Subject, Title: rec.Title, Description: rec.Description,
		Window: w, Stability: "tentative", Activity: rec.Activity,
		Location: append([]string(nil), rec.Location...), Parties: append([]string(nil), rec.Parties...),
		Serves: []Ref{{ID: rec.ID, Role: RoleInstanceOf}}, Occurrence: day.String(),
		Source: rec.Source, Timestamp: rec.Timestamp, Acknowledgements: []Acknowledgement{},
	}
	if rec.Duration != nil {
		dd := *rec.Duration
		o.Duration = &dd
	}
	o.SetFormat(rec.Format())
	return o
}

// Materialised returns in as the instance an act writes: a new id, and the
// act's source and time. An intention that already has a file is returned as
// it is. Nothing is written here; the act's own write does that, so a refused
// act leaves nothing.
func Materialised(in *Intention, src Source, at time.Time) *Intention {
	if !in.IsDerived() {
		return in
	}
	c := *in
	c.ID = MintID(TypeIntention)
	c.Source, c.Timestamp = src, at
	return &c
}
