// Package model is the format layer of the Intentions Format: object types,
// identifiers, the YAML codec with canonical field order, the field rules
// shared by writes and validation, and the write policy. It has no
// filesystem access.
package model

import (
	"sort"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/nodelogicau/intentions-cli/internal/temporal"
)

// Format versions. Format is the one this implementation writes; it reads
// every entry in KnownFormats, each object under the format of its workspace.
const (
	Format01 = "intentions/0.1"
	Format02 = "intentions/0.2"
	Format03 = "intentions/0.3"
	Format   = Format03
)

// KnownFormats lists the format versions this implementation reads, oldest first.
var KnownFormats = []string{Format01, Format02, Format03}

// KnownFormat reports whether f is a format version this implementation reads.
func KnownFormat(f string) bool { return oneOf(f, KnownFormats) }

// Derives reports whether a format computes the occurrences of a recurring
// intention on read and files objects by month, both new in intentions/0.3.
func Derives(f string) bool { return f == Format03 }

// formatOf returns the object's format, the current one when unset.
func formatOf(f string) string {
	if f == "" {
		return Format
	}
	return f
}

// Commitment origins.
const (
	OriginResolution = "resolution"
	OriginImport     = "import"
)

// Type is an object or record type.
type Type string

// The five file-backed types.
const (
	TypeDesire       Type = "desire"
	TypeIntention    Type = "intention"
	TypeAvailability Type = "availability"
	TypeCommitment   Type = "commitment"
	TypeResolution   Type = "resolution"
)

// Types lists the file-backed types in directory order.
var Types = []Type{TypeDesire, TypeIntention, TypeAvailability, TypeCommitment, TypeResolution}

// Prefix returns the id prefix for the type.
func (t Type) Prefix() string {
	switch t {
	case TypeDesire:
		return "des"
	case TypeIntention:
		return "int"
	case TypeAvailability:
		return "avl"
	case TypeCommitment:
		return "cmt"
	case TypeResolution:
		return "res"
	}
	return ""
}

// Dir returns the workspace directory for the type.
func (t Type) Dir() string {
	switch t {
	case TypeDesire:
		return "desires"
	case TypeIntention:
		return "intentions"
	case TypeAvailability:
		return "availability"
	case TypeCommitment:
		return "commitments"
	case TypeResolution:
		return "resolutions"
	}
	return ""
}

// Source says who an object or record is on behalf of and which hand wrote it.
// Canonical order: author, harness, model.
type Source struct {
	Author  string `json:"author,omitempty"`
	Harness string `json:"harness,omitempty"`
	Model   string `json:"model,omitempty"`
}

// IsZero reports whether no field is set.
func (s Source) IsZero() bool { return s == Source{} }

// Ref is an outbound serves reference. Canonical order: id, role.
type Ref struct {
	ID   string `json:"id"`
	Role string `json:"role"`
}

// Serves roles.
const (
	RoleInOrderTo    = "in-order-to"
	RoleForTheSakeOf = "for-the-sake-of"
	RoleInstanceOf   = "instance-of"
)

// Roles lists the admitted serves roles.
var Roles = []string{RoleInOrderTo, RoleForTheSakeOf, RoleInstanceOf}

// Party is a commitment party. Canonical order: uri, status.
type Party struct {
	URI    string `json:"uri"`
	Status string `json:"status"`
}

// Successors returns every id superseded_by names: the list, or the single
// id as one element, or nil.
func (r *Retired) Successors() []string {
	if r == nil {
		return nil
	}
	if r.SupersededByList != nil {
		return r.SupersededByList
	}
	if r.SupersededBy != "" {
		return []string{r.SupersededBy}
	}
	return nil
}

// SetSuccessors records the successors a writer was given: one as an id, two
// or more as a list sorted by id. Repeats are kept, so that CheckRetirement
// refuses them rather than a typo being silently collapsed.
func (r *Retired) SetSuccessors(ids []string) {
	r.SupersededBy, r.SupersededByList = "", nil
	switch len(ids) {
	case 0:
	case 1:
		r.SupersededBy = ids[0]
	default:
		r.SupersededByList = append([]string(nil), ids...)
		sort.Strings(r.SupersededByList)
	}
}

// SupersededByValue is superseded_by as results show it, mirroring the file:
// a string for one successor, a list for a split, "" for none.
func (r *Retired) SupersededByValue() any {
	if r != nil && r.SupersededByList != nil {
		return r.SupersededByList
	}
	if r == nil {
		return ""
	}
	return r.SupersededBy
}

// Party statuses.
var PartyStatuses = []string{"tentative", "accepted", "declined"}

// ValidPartyStatus reports whether s is an admitted party status.
func ValidPartyStatus(s string) bool { return oneOf(s, PartyStatuses) }

// Retired is the single retirement record. Canonical order: kind, reason,
// superseded_by, source, timestamp.
type Retired struct {
	Kind         string
	Reason       string
	SupersededBy string
	// SupersededByList holds superseded_by when it is a sequence: a terminus
	// refined into several. Decoded on any object, of any length, so that
	// validate can report a misplaced, short or repeated list. Exactly one of
	// SupersededBy and SupersededByList is set on a well-formed record.
	SupersededByList []string
	AdoptedAs        string // on a desire retired as adopted: the intention it became
	Source           Source
	Timestamp        time.Time
}

// Retirement kinds per type.
var (
	IntentionRetirementKinds    = []string{"fulfilled", "abandoned", "superseded"}
	AvailabilityRetirementKinds = []string{"retracted", "superseded"}
	CommitmentRetirementKinds   = []string{"cancelled"}
)

// Acknowledgement is an entry in an acknowledgements list. Canonical order:
// kind, counterpart, counterpart_version, reason, source, timestamp.
type Acknowledgement struct {
	Kind               string
	Counterpart        string
	CounterpartVersion string
	Reason             string
	Source             Source
	Timestamp          time.Time
}

// Policy is an auto_select or auto_firm condition. Canonical order:
// max_duration, stability.
type Policy struct {
	MaxDuration *temporal.Duration
	Stability   string
}

// Stability values.
var Stabilities = []string{"tentative", "firm"}

// Preference values.
var Preferences = []string{"earliest", "latest", "adjacent", "spread"}

// Scope values, in widening order.
var Scopes = []string{"personal", "organisation", "public"}

// External is the single link to an external calendar object.
type External struct {
	System string
	UID    string
}

// External systems.
var ExternalSystems = []string{"icalendar", "jscalendar"}

// Extra is a field this implementation does not know, preserved verbatim.
type Extra struct {
	Key  string
	Node *yaml.Node
}

// Intention is what a person means to do. Canonical order: id, version,
// subject, title, description, duration, window, stability, firmed_under,
// activity, location, parties, serves, cadence, habit, occurrence, placement,
// external, preference, auto_select, auto_firm, reference, source, timestamp,
// acknowledgements, retired.
type Intention struct {
	format           string
	ID               string
	Subject          string
	Title            string
	Description      string
	Duration         *temporal.DurationSpec
	Window           *temporal.Window
	Stability        string
	FirmedUnder      string // the policy under which a harness set firm; outside the projection
	Activity         string
	Location         []string
	Parties          []string
	Serves           []Ref
	Cadence          *temporal.Cadence
	Habit            bool // held as habit: no plan; written only when true
	Occurrence       string
	Placement        *temporal.Placement
	External         *External // the calendar hold written for the placement; outside the projection
	Preference       string
	AutoSelect       *Policy
	AutoFirm         *Policy
	Reference        string
	Source           Source
	Timestamp        time.Time
	Acknowledgements []Acknowledgement
	Retired          *Retired
	Version          string // cached; the computed value is authoritative
	Extras           []Extra
}

// Availability is a standing statement of capacity. Canonical order: id,
// version, subject, title, description, duration, window, conditional, location,
// cadence, valid_until, scope, source, timestamp, retired.
type Availability struct {
	format      string
	ID          string
	Subject     string
	Title       string
	Description string
	Capacity    *temporal.DurationSpec // the capacity offered per occasion; spelled duration under intentions/0.1
	Window      *temporal.Window
	Activities  []string // activity terms this supply is good for; spelled conditional under intentions/0.1
	Location    []string
	Cadence     *temporal.Cadence
	ValidUntil  temporal.ValidUntil
	Scope       string
	Source      Source
	Timestamp   time.Time
	Retired     *Retired
	Version     string
	Extras      []Extra
}

// Commitment is the interpersonal object. Canonical order: id, version, parties,
// placement, intention, origin, transparent, external, title, description,
// source, timestamp, acknowledgements, retired.
type Commitment struct {
	format           string
	ID               string
	Parties          []Party
	Placement        *temporal.Placement
	Intention        string
	Origin           string // OriginResolution or OriginImport
	Resolution       string // the RESOLUTION record's id, present iff Origin is OriginResolution
	Transparent      *bool
	External         *External
	Title            string
	Description      string
	Source           Source
	Timestamp        time.Time
	Acknowledgements []Acknowledgement
	Retired          *Retired
	Version          string
	Extras           []Extra
}

// Resolution is the record of a selection. Canonical order: id, version, intention,
// placement, selector, candidates_considered, displaced, source, timestamp.
type Resolution struct {
	format               string
	ID                   string
	Intention            string
	Placement            *temporal.Placement
	Selector             string
	CandidatesConsidered *int
	Displaced            []string
	Source               Source
	Timestamp            time.Time
	// Supply names the availabilities the placement was chosen against. It is
	// an implementation-added field, written after the specified fields and
	// outside the projection.
	Supply []string
	// Presumed names the parties that contributed no supply because the
	// workspace does not track them: whose time this placement assumes
	// without evidence. Written after supply and outside the projection.
	Presumed []string
	Version  string
	Extras   []Extra
}

// Object is any file-backed object or record.
type Object interface {
	GetID() string
	GetType() Type
	GetSource() Source
	GetRetired() *Retired
	// Refs returns every outbound reference id, sorted and unique.
	Refs() []string
	// SubjectURI is the subject, or empty for types that have none.
	SubjectURI() string
	// Format is the format version the object was read under or will be
	// written under; SetFormat changes it, which is what migration does.
	Format() string
	SetFormat(f string)
	// CachedVersion is the version field as read from the file.
	CachedVersion() string
	SetVersion(v string)
}

func (o *Intention) GetID() string         { return o.ID }
func (o *Intention) GetType() Type         { return TypeIntention }
func (o *Intention) GetSource() Source     { return o.Source }
func (o *Intention) GetRetired() *Retired  { return o.Retired }
func (o *Intention) SubjectURI() string    { return o.Subject }
func (o *Intention) CachedVersion() string { return o.Version }
func (o *Intention) Format() string        { return formatOf(o.format) }
func (o *Intention) SetFormat(f string)    { o.format = f }
func (o *Intention) SetVersion(v string)   { o.Version = v }
func (o *Intention) Refs() []string {
	var ids []string
	for _, r := range o.Serves {
		ids = append(ids, r.ID)
	}
	if o.Window != nil && o.Window.Relative != nil {
		ids = append(ids, o.Window.Relative.Target)
	}
	ids = append(ids, o.Retired.Successors()...)
	return uniqueSorted(ids)
}

// IsRecurring reports whether the intention carries a cadence.
func (o *Intention) IsRecurring() bool { return o.Cadence != nil }

// HeldAsHabit reports whether habit takes effect on the intention: it carries
// habit and was read under intentions/0.2 or later. Under 0.1 the field has no place in
// the projection, so it is given no effect until migrate. Every behaviour
// reads this, never the raw field.
func (o *Intention) HeldAsHabit() bool { return o.Habit && o.Format() != Format01 }

// HoldsUID reports whether o carries the calendar hold link uid, under
// system when one is given.
func (o *Intention) HoldsUID(uid, system string) bool {
	return o.External != nil && o.External.UID == uid && (system == "" || o.External.System == system)
}

// Dormant reports whether o is a dormant instance of a habit, and of which
// recurring intention: unretired, unplaced, and instance-of a recurring
// intention held as habit. A placed instance is never dormant.
func Dormant(g Graph, o *Intention) (string, bool) {
	if o.Retired != nil || o.Placement != nil {
		return "", false
	}
	id := o.InstanceOf()
	if id == "" {
		return "", false
	}
	obj, ok := g.Get(id)
	rec, isIntention := obj.(*Intention)
	if !ok || !isIntention || !rec.HeldAsHabit() {
		return "", false
	}
	return id, true
}

// IsTerminus reports whether the intention is a terminus: no window, no
// duration, no outbound serves references. Only a terminus may carry a policy
// condition.
func (o *Intention) IsTerminus() bool {
	return o.Window == nil && o.Duration == nil && len(o.Serves) == 0
}

// IsPolicy reports whether the intention is a terminus carrying a condition.
func (o *Intention) IsPolicy() bool {
	return o.IsTerminus() && (o.AutoSelect != nil || o.AutoFirm != nil)
}

// HasCondition reports whether the intention carries auto_select or auto_firm.
func (o *Intention) HasCondition() bool { return o.AutoSelect != nil || o.AutoFirm != nil }

// InstanceOf returns the standing intention id when this is an instance.
func (o *Intention) InstanceOf() string {
	for _, r := range o.Serves {
		if r.Role == RoleInstanceOf {
			return r.ID
		}
	}
	return ""
}

func (o *Availability) GetID() string         { return o.ID }
func (o *Availability) GetType() Type         { return TypeAvailability }
func (o *Availability) GetSource() Source     { return o.Source }
func (o *Availability) GetRetired() *Retired  { return o.Retired }
func (o *Availability) SubjectURI() string    { return o.Subject }
func (o *Availability) CachedVersion() string { return o.Version }
func (o *Availability) Format() string        { return formatOf(o.format) }
func (o *Availability) SetFormat(f string)    { o.format = f }
func (o *Availability) SetVersion(v string)   { o.Version = v }
func (o *Availability) Refs() []string {
	var ids []string
	if o.Window != nil && o.Window.Relative != nil {
		ids = append(ids, o.Window.Relative.Target)
	}
	ids = append(ids, o.Retired.Successors()...)
	return uniqueSorted(ids)
}

func (o *Commitment) GetID() string         { return o.ID }
func (o *Commitment) GetType() Type         { return TypeCommitment }
func (o *Commitment) GetSource() Source     { return o.Source }
func (o *Commitment) GetRetired() *Retired  { return o.Retired }
func (o *Commitment) SubjectURI() string    { return "" }
func (o *Commitment) CachedVersion() string { return o.Version }
func (o *Commitment) Format() string        { return formatOf(o.format) }
func (o *Commitment) SetFormat(f string)    { o.format = f }
func (o *Commitment) SetVersion(v string)   { o.Version = v }
func (o *Commitment) Refs() []string {
	var ids []string
	if o.Intention != "" {
		ids = append(ids, o.Intention)
	}
	if o.Resolution != "" {
		ids = append(ids, o.Resolution)
	}
	ids = append(ids, o.Retired.Successors()...)
	return uniqueSorted(ids)
}

// IsTransparent reports the effective transparency; absent means false.
func (o *Commitment) IsTransparent() bool { return o.Transparent != nil && *o.Transparent }

func (o *Resolution) GetID() string         { return o.ID }
func (o *Resolution) GetType() Type         { return TypeResolution }
func (o *Resolution) GetSource() Source     { return o.Source }
func (o *Resolution) GetRetired() *Retired  { return nil }
func (o *Resolution) SubjectURI() string    { return "" }
func (o *Resolution) CachedVersion() string { return o.Version }
func (o *Resolution) Format() string        { return formatOf(o.format) }
func (o *Resolution) SetFormat(f string)    { o.format = f }
func (o *Resolution) SetVersion(v string)   { o.Version = v }
func (o *Resolution) Refs() []string {
	ids := []string{}
	if o.Intention != "" {
		ids = append(ids, o.Intention)
	}
	ids = append(ids, o.Displaced...)
	return uniqueSorted(ids)
}

// NewObject returns an empty object of the type.
func NewObject(t Type) Object {
	switch t {
	case TypeDesire:
		return &Desire{}
	case TypeIntention:
		return &Intention{}
	case TypeAvailability:
		return &Availability{}
	case TypeCommitment:
		return &Commitment{}
	case TypeResolution:
		return &Resolution{}
	}
	return nil
}
