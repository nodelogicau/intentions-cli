package mcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/intentions-cli/internal/apperr"
	"github.com/nodelogicau/intentions-cli/internal/consistency"
	"github.com/nodelogicau/intentions-cli/internal/model"
	"github.com/nodelogicau/intentions-cli/internal/projection"
	"github.com/nodelogicau/intentions-cli/internal/query"
	"github.com/nodelogicau/intentions-cli/internal/render"
	"github.com/nodelogicau/intentions-cli/internal/resolve"
	"github.com/nodelogicau/intentions-cli/internal/store"
	"github.com/nodelogicau/intentions-cli/internal/temporal"
)

func (s *Server) registerTools() {
	sdk.AddTool(s.srv, &sdk.Tool{Name: "intention_add", Annotations: additive, InputSchema: requiring[intentionIn]("title"),
		Description: "Record what a person means to do: a duration and a window, never a slot. Always tentative; a harness may draft but may not make it firm here (see intention_firm). List first (intention_list) so you edit an existing intention rather than write a second one for the same thing; something done for an existing intention is its own intention, added here with serves [{id, role: in-order-to}] naming it. An intention that is not a terminus should serve one (serves [{id, role: for-the-sake-of}] naming a firm terminus of the subject, or an intention that reaches one); an unserved write is refused, except in a 0.1 workspace, where it is accepted with a warning under findings. Writes one YAML file for a person to review; results equal `intentions intention add --json`."},
		s.intentionAdd)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "intention_edit", Annotations: additive,
		Description: "Edit an intention in place, or one occasion of a recurring intention by its address <recurring id>@<date> (moving Saturday's shop to Sunday edits that day only): fill the plan in as it becomes definite. Do not write onto an intention the duration, window or cadence of something done for it: add that with intention_add, serving it in-order-to. Each field given replaces its own; each window anchor given replaces its own; `clear` removes optional fields. Prose edits leave the version unchanged. Refuses a retired intention, a subject change, a cycle in serves, firm by a harness without policy, and habit: true from you, since holding a recurring intention as habit is the person's act: suggest it after a run of fulfilled instances and give them `intentions intention edit <id> --habit`; habit: false (or clear: [habit]) brings the plan back and is yours to do when they ask. After writing a busy hold to the person's calendar for a placed intention with no parties, record it as external {system, uid}: no policy, version unchanged; refused on an unplaced intention, on one with parties (its hold belongs on its commitment), and for a uid another intention holds. Results equal `intentions intention edit --json`."},
		s.intentionEdit)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "intention_firm", Annotations: additive,
		Description: "Set stability to firm. A person's act needs nothing; a harness (you, when this session identifies one) must pass `policy`, a terminus of the subject carrying auto_firm whose terms the intention satisfies, and the file then records firmed_under. Refused otherwise: never firm because the person sounds sure. A terminus is the person's word and grounds nothing until they firm it; no policy applies to one. Only the person firms it: when this client can ask them, calling intention_firm on a tentative terminus puts the question to them in the client's own form, and the firm is written as their act only if they confirm (the result then carries confirmed_by: elicitation); when the refusal names terminus_ask, call that, which shows them a view where they firm it themselves; otherwise give them `intentions intention firm <id>` to run in the CLI. Call it on a terminus only when the person has asked to firm it, never because they sound sure."},
		s.intentionFirm)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "intention_retire", Annotations: additive,
		Description: "Append a retirement record: fulfilled, abandoned, or superseded (with superseded_by). Retire one occasion of a recurring intention by its address <recurring id>@<date>: abandoned skips that day and no other. Nothing is deleted; the file stays and every reference to it still resolves. A retired intention refuses further edits. A terminus admits abandoned and superseded only, superseded by a terminus of its subject, or by an array of two or more when one self was found to be several (the result then names each dependent left resting on the split: ask the person which successor each is for, and never re-point one yourself); a firm terminus, or a draft the person wrote, is the person's to retire in the CLI, and you may retire only a tentative terminus you drafted. Retiring a terminus that something still rests on is refused: suggest the person supersede it with one or more termini, at least one firm, when the reason has changed, or set it tentative to withdraw it."},
		s.intentionRetire)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "intention_show", Annotations: readOnly,
		Description: "One intention, or one occasion of a recurring intention by its address <recurring id>@<date>, with its computed version, resolved serves targets, and current consistency flags. Results equal `intentions intention show --json`."},
		s.intentionShow)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "intention_list", Annotations: readOnly,
		Description: "Every intention (active by default), filtered by subject, activity, stability, recurring, placed, unplaced, instances_of, or retired. Lists only intentions that have files: for what a recurring intention yields call occurrences. Call this before intention_add. With external (a uid), the intention holding that calendar event, retired or not: call it before importing an event, and import nothing that matches."},
		s.intentionList)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "availability_add", Annotations: additive, InputSchema: requiring[availabilityIn]("subject", "capacity", "window"),
		Description: "Record capacity: a standing statement that a particular (a person, a room, anything with a URI) has a duration of capacity within a window, optionally for certain activities (conditional), at certain places, recurring by cadence. Capacity is a fact about the person: record what they told you, never what an empty calendar suggests and never to make a resolution succeed. Only for the people this workspace tracks, not for external parties."},
		s.availabilityAdd)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "availability_renew", Annotations: additive,
		Description: "Advance valid_until on the same availability, when the person reconfirms it. Never moves it earlier."},
		s.availabilityRenew)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "availability_supersede", Annotations: additive,
		Description: "Change an availability's terms (window, clock, duration, conditional, location) by creating a new one from it and retiring the old as superseded pointing at the new. The only way terms change; every reference to the old id stays valid."},
		s.availabilitySupersede)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "availability_retire", Annotations: additive,
		Description: "Append a retirement record to an availability: retracted, or superseded with superseded_by. Nothing is deleted."},
		s.availabilityRetire)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "availability_list", Annotations: readOnly,
		Description: "Every availability (active by default), filtered by subject, conditional, scope, or retired, each with its effective validity horizon."},
		s.availabilityList)
	s.registerCommitmentTools()
	s.registerImportTools()
	s.registerDesireTools()
	sdk.AddTool(s.srv, &sdk.Tool{Name: "generate", Annotations: additive,
		Description: "Only on a workspace older than intentions/0.3, and refused on one that is: occurrences are computed there, and the occurrences tool lists them. Materialise instances of recurring intentions over a horizon (default resolver.horizon from now). Idempotent on (recurring, occurrence); a retired instance is never regenerated. Use it when the person asks to plan a named period, narrowed with `horizon` and `recurring`; `resolve` already materialises what its own range needs, so creating a recurring intention should not be followed by a generate."},
		s.generate)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "occurrences", Annotations: readOnly,
		Description: "What recurring intentions yield over a range (default now to resolver.horizon), computed from each as it stands now, with the id of the instance where something has been done to that occasion. Writes nothing. An occasion has no file until someone acts on it: pass its `address` to select, intention_edit, intention_firm, intention_retire, resolve or intention_show in place of an id. A past range shows what the rule gives now, never a record of what was planned or done. Results equal `intentions occurrences --json`."},
		s.occurrencesTool)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "resolve", Annotations: additive,
		Description: "Rank candidate placements for one intention against the availability of its subject and every party: rank 1 displaces nothing, rank 2 only tentative things, rank 3 something firm or accepted; then by preference, then earliest. Chooses nothing and writes nothing (before intentions/0.3 it writes the instances it generates over its range). Takes an id or an occurrence address <recurring id>@<date>. A party the workspace holds no availability for constrains no supply and is returned in `presumed`, whose time the placement assumes without evidence; say so when you put the candidates to the person, then call select with their choice."},
		s.resolveTool)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "select", Annotations: additive,
		Description: "The recorded act of selection. `candidate` is the person's choice (1-based into the full ranked set). `policy` is the only way a harness selects alone: a terminus of the subject carrying auto_select that covers the intention, and only when a rank-1 candidate exists. Writes the RESOLUTION record, the placement, and a commitment with every party tentative when there are parties. Displaced objects are listed and never changed. Selecting for an occurrence address writes that occasion as an instance, whose id is in the result. `replace` re-resolves a placed intention."},
		s.selectTool)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "unresolved", Annotations: readOnly,
		Description: "Every active intention still without a placement and what stands in its way, soonest deadline first: ready (candidate count, best rank), blocked (on a relational target with no placement), no_candidates (the resolver's reason), incomplete (duration or window missing), unresolvable (a serves cycle). An intention that only holds others together, with neither duration nor window while an unretired one serves it in-order-to, is left out. A dry resolution; writes nothing. Each occasion of a recurring intention within the horizon appears under its address <recurring id>@<date>, which every tool that takes an intention accepts; one nobody acted on leaves the list when its window passes. Results equal `intentions unresolved --json`."},
		s.unresolvedTool)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "check", Annotations: readOnly,
		Description: "The consistency check: window-clash, condition-mismatch, location-mismatch, expired-ground, intention-inconsistency, party-declined, cycle. Flags are computed, never stored, never decisions; one already acknowledged against the counterpart's current version is suppressed. Optionally scoped to ids."},
		s.checkTool)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "acknowledge", Annotations: additive,
		Description: "Record that the person has seen a specific flag against a specific state of its counterpart and is proceeding anyway. Only on their word. Lapses when the counterpart's projection changes; never a way to silence a flag for good."},
		s.acknowledgeTool)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "bounds", Annotations: readOnly,
		Description: "What a window means in clock time: the intervals an object's window (or an ad hoc calendar/clock) admits in the resolver's timezone. Writes nothing."},
		s.boundsTool)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "validate", Annotations: readOnly,
		Description: "Check the whole workspace against the format: errors, warnings, info. Results equal `intentions validate --json`; ok is false when any error is found."},
		s.validateTool)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "migrate", Annotations: destructive,
		Description: "Move the workspace to intentions/0.3, the person's act: each file goes to the month its id was minted in, unchanged, and format and the index are rewritten; from 0.1, shapes, names and versions are rewritten first and acknowledgements carried across so nothing lapses. Refused, writing nothing, while an intention reaches no firm terminus (from 0.1), a recurring intention has no start, or an id yields no month, naming them. On a 0.3 workspace it moves files a late merge left at old paths. `prune`, only when the person asks, also deletes instances that say nothing beyond their rule, and needs a call with check first. Call with check to report what would change and write nothing; report that to the person and let them run the migration, on a clean checkout, reviewing the diff. Results equal `intentions migrate --json`."},
		s.migrateTool)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "workspace_status", Annotations: readOnly,
		Description: "The bound workspace: root, default subject, object counts, validate summary, flag count, and, inside a git checkout, workspace files not yet committed (read-only; never runs a git command that writes). It counts but does not list: call check to see the flags and validate to see the problems."},
		s.workspaceStatus)
}

// --- intention inputs -------------------------------------------------------

type servesIn struct {
	ID   string `json:"id" jsonschema:"the target intention"`
	Role string `json:"role" jsonschema:"in-order-to | for-the-sake-of | instance-of"`
}

type intentionIn struct {
	Title       string     `json:"title,omitempty" jsonschema:"prose title (required on add)"`
	Description string     `json:"description,omitempty" jsonschema:"prose"`
	Subject     string     `json:"subject,omitempty" jsonschema:"URI of the particular whose intention this is (add only; default: the workspace's defaults.subject)"`
	Duration    any        `json:"duration,omitempty" jsonschema:"ISO 8601 duration such as PT90M, or {nominal, min, max}"`
	Window      *windowIn  `json:"window,omitempty" jsonschema:"the bounds as the person expressed them: calendar, clock, relative; never a computed start"`
	Stability   string     `json:"stability,omitempty" jsonschema:"tentative (default) or firm; firm by a harness needs policy"`
	Activity    string     `json:"activity,omitempty" jsonschema:"lowercase kebab-case term matched against availability conditional; reuse terms already in the workspace"`
	Location    []string   `json:"location,omitempty" jsonschema:"URIs at one of which this must happen"`
	Parties     []string   `json:"parties,omitempty" jsonschema:"URIs of other particulars whose availability must be satisfied"`
	Serves      []servesIn `json:"serves,omitempty" jsonschema:"outbound references: in-order-to a means to an end, for-the-sake-of a terminus"`
	Cadence     string     `json:"cadence,omitempty" jsonschema:"RRULE with date-level parts only; makes this recurring and needs a calendar anchor"`
	Habit       *bool      `json:"habit,omitempty" jsonschema:"true holds a recurring intention as habit, the person's act, refused for you: suggest it instead; false clears it, which you may do when the person wants the plan back"`
	Preference  string     `json:"preference,omitempty" jsonschema:"earliest | latest | adjacent | spread"`
	AutoSelect  string     `json:"auto_select,omitempty" jsonschema:"policy condition on a terminus: max_duration=PT30M,stability=tentative"`
	AutoFirm    string     `json:"auto_firm,omitempty" jsonschema:"policy condition on a terminus: max_duration=PT30M"`
	Reference   string     `json:"reference,omitempty" jsonschema:"informal pointer to any record outside the workspace, as a URI or other string; never validated"`
	Policy      string     `json:"policy,omitempty" jsonschema:"id of the terminus carrying auto_firm that authorises a harness to set firm"`
	Timestamp   string     `json:"timestamp,omitempty" jsonschema:"RFC 3339 assertion time; default now"`
	Source      *sourceIn  `json:"source,omitempty"`
}

type intentionEditIn struct {
	ID string `json:"id" jsonschema:"the intention to edit, or an occurrence address <recurring id>@<date>"`
	intentionIn
	External *externalIn `json:"external,omitempty" jsonschema:"the calendar hold you wrote for this placed intention with no parties: {system: icalendar|jscalendar, uid}; needs no policy and leaves the version unchanged"`
	Clear    []string    `json:"clear,omitempty" jsonschema:"optional fields to remove: description, duration, window, calendar, clock, relative, activity, location, parties, serves, cadence, habit, external, preference, auto_select, auto_firm, reference"`
}

type externalIn struct {
	System string `json:"system" jsonschema:"icalendar or jscalendar"`
	UID    string `json:"uid" jsonschema:"the event's UID (iCalendar) or uid (JSCalendar)"`
}

// apply merges an input into an intention. Fields present replace their own.
func (s *Server) apply(in intentionIn, clear []string, o *model.Intention, g *store.Graph, ctx temporal.Context) error {
	cleared := func(n string) bool { return has(clear, n) }
	if in.Title != "" {
		o.Title = in.Title
	}
	if in.Description != "" {
		o.Description = in.Description
	}
	if cleared("description") {
		o.Description = ""
	}
	if in.Duration != nil {
		d, err := durationIn(in.Duration)
		if err != nil {
			return err
		}
		o.Duration = d
	}
	if cleared("duration") {
		o.Duration = nil
	}
	if cleared("window") {
		o.Window = nil
	} else if o.Window != nil {
		w := *o.Window
		if cleared("calendar") {
			w.Calendar = nil
		}
		if cleared("clock") {
			w.Clock = nil
		}
		if cleared("relative") {
			w.Relative = nil
		}
		if w.IsZero() {
			o.Window = nil
		} else {
			o.Window = &w
		}
	}
	w, err := window(in.Window, o.Window, ctx, g)
	if err != nil {
		return err
	}
	o.Window = w
	if in.Stability != "" {
		o.Stability = in.Stability
		if o.Stability != "firm" {
			o.FirmedUnder = ""
		}
	}
	if in.Activity != "" {
		o.Activity = in.Activity
	}
	if cleared("activity") {
		o.Activity = ""
	}
	if in.Location != nil {
		if err := checkURIs("location", in.Location); err != nil {
			return err
		}
		o.Location = model.SortStrings(in.Location)
	}
	if cleared("location") {
		o.Location = nil
	}
	if in.Parties != nil {
		if err := checkURIs("parties", in.Parties); err != nil {
			return err
		}
		o.Parties = model.SortStrings(in.Parties)
	}
	if cleared("parties") {
		o.Parties = nil
	}
	if in.Serves != nil {
		refs := make([]model.Ref, 0, len(in.Serves))
		for _, r := range in.Serves {
			id, err := g.Refer(r.ID)
			if err != nil {
				return err
			}
			refs = append(refs, model.Ref{ID: id, Role: r.Role})
		}
		o.Serves = model.SortRefs(refs)
	}
	if cleared("serves") || o.Serves == nil {
		o.Serves = []model.Ref{}
	}
	if in.Cadence != "" {
		c, err := cadenceIn(in.Cadence)
		if err != nil {
			return err
		}
		o.Cadence = c
	}
	if cleared("cadence") {
		o.Cadence = nil
	}
	if in.Habit != nil {
		o.Habit = *in.Habit
	}
	if cleared("habit") {
		o.Habit = false
	}
	if in.Preference != "" {
		o.Preference = in.Preference
	}
	if cleared("preference") {
		o.Preference = ""
	}
	if in.AutoSelect != "" {
		p, err := policyIn("auto_select", in.AutoSelect)
		if err != nil {
			return err
		}
		o.AutoSelect = p
	}
	if cleared("auto_select") {
		o.AutoSelect = nil
	}
	if in.AutoFirm != "" {
		p, err := policyIn("auto_firm", in.AutoFirm)
		if err != nil {
			return err
		}
		o.AutoFirm = p
	}
	if cleared("auto_firm") {
		o.AutoFirm = nil
	}
	if in.Reference != "" {
		o.Reference = in.Reference
	}
	if cleared("reference") {
		o.Reference = ""
	}
	return nil
}

// checkWrite applies the workspace-level write policy and settles firmed_under.
// attachFindings puts what validate would say about the written intention on
// the result under "findings", absent when nothing warrants one, and returns
// them for the text content.
func attachFindings(out map[string]any, g *store.Graph, o *model.Intention) []query.Finding {
	fs := query.WriteFindings(g, o)
	if len(fs) > 0 {
		out["findings"] = fs
	}
	return fs
}

// noteMaterialised says on a write's result that the act wrote an occurrence
// as an instance, and which address named it.
func noteMaterialised(out map[string]any, address string) {
	if address != "" {
		out["materialised"] = address
	}
}

func findingsText(fs []query.Finding) string {
	var b strings.Builder
	for _, f := range fs {
		fmt.Fprintf(&b, "\n  %s %s: %s", f.Severity, f.Code, f.Message)
	}
	return b.String()
}

func checkWrite(g *store.Graph, before, o *model.Intention, act model.Source, policy string) error {
	if before != nil {
		if err := model.CheckNotRetired(before); err != nil {
			return err
		}
		if err := model.CheckSubjectUnchanged(before.Subject, o.Subject); err != nil {
			return err
		}
	}
	if err := model.CheckServes(g, o.ID, o.Serves); err != nil {
		return err
	}
	if o.Stability == "firm" && (before == nil || before.Stability != "firm") {
		target := o
		if before != nil {
			target = before
		}
		fu, err := model.CheckFirm(g, target, act, policy)
		if err != nil {
			return err
		}
		o.FirmedUnder, o.Source = fu, act
	}
	if o.Stability != "firm" {
		o.FirmedUnder = ""
	}
	return query.RefuseUnserved(g, o)
}

func (s *Server) flagsOn(e resolve.Env, id string) []consistency.Flag {
	all, err := consistency.Check(e, []string{id})
	if err != nil {
		return []consistency.Flag{}
	}
	out := []consistency.Flag{}
	for _, f := range all {
		if f.Subject == id {
			out = append(out, f)
		}
	}
	return out
}

func (s *Server) intentionAdd(ctx context.Context, req *sdk.CallToolRequest, in intentionIn) (*sdk.CallToolResult, any, error) {
	if strings.TrimSpace(in.Title) == "" {
		return errResult(apperr.Usage("title is required")), nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	g, err := s.load()
	if err != nil {
		return errResult(err), nil, nil
	}
	at, err := now("")
	if err != nil {
		return errResult(err), nil, nil
	}
	ts, err := timestamp(in.Timestamp, at)
	if err != nil {
		return errResult(err), nil, nil
	}
	src := s.source(req, in.Source)
	if src.Author == "" {
		return errResult(apperr.Refused("an author is required: pass source.author, or set defaults.source.author in intentions.yaml; a speech act with no speaker is not one")), nil, nil
	}
	o := &model.Intention{ID: model.MintID(model.TypeIntention), Stability: "tentative", Source: src, Timestamp: ts, Acknowledgements: []model.Acknowledgement{}, Serves: []model.Ref{}}
	o.Subject = Clean(in.Subject)
	if o.Subject == "" {
		o.Subject = s.ws.Config.Defaults.Subject
	}
	if o.Subject == "" {
		return errResult(apperr.Refused("subject is required: pass subject, or set defaults.subject in intentions.yaml; this workspace has no default")), nil, nil
	}
	g.ActingAs(src, ts)
	if err := s.apply(in, nil, o, g, s.ws.Config.Context(at)); err != nil {
		return errResult(err), nil, nil
	}
	if err := model.CheckHabit(nil, o, src, g.Format); err != nil {
		return errResult(err), nil, nil
	}
	if ps := model.Check(o); len(ps) > 0 {
		return errResult(apperr.Invalid("%s", ps.Error())), nil, nil
	}
	if err := checkWrite(g, nil, o, src, in.Policy); err != nil {
		return errResult(err), nil, nil
	}
	if err := s.write(g, o); err != nil {
		return errResult(err), nil, nil
	}
	out, err := render.Object(o)
	if err != nil {
		return errResult(err), nil, nil
	}
	out["created"] = true
	if in.Policy != "" && o.Stability == "firm" {
		out["policy"] = in.Policy
	}
	fs := attachFindings(out, g, o)
	return okResult(fmt.Sprintf("Created %s (%s)", o.ID, o.Version) + findingsText(fs)), out, nil
}

func (s *Server) intentionEdit(ctx context.Context, req *sdk.CallToolRequest, in intentionEditIn) (*sdk.CallToolResult, any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, err := s.load()
	if err != nil {
		return errResult(err), nil, nil
	}
	before, err := getIntention(g, in.ID)
	if err != nil {
		return errResult(err), nil, nil
	}
	at, err := now("")
	if err != nil {
		return errResult(err), nil, nil
	}
	src := s.source(req, in.Source)
	ts, err := writeTime(in.Timestamp)
	if err != nil {
		return errResult(err), nil, nil
	}
	g.ActingAs(src, ts)
	o := *before
	o.Serves = append([]model.Ref(nil), before.Serves...)
	if err := s.apply(in.intentionIn, in.Clear, &o, g, s.ws.Config.Context(at)); err != nil {
		return errResult(err), nil, nil
	}
	if in.External != nil {
		o.External = &model.External{System: in.External.System, UID: in.External.UID}
	}
	if has(in.Clear, "external") {
		o.External = nil
	}
	if err := model.CheckHabit(before, &o, src, g.Format); err != nil {
		return errResult(err), nil, nil
	}
	if err := model.CheckHold(g.Intentions(), before, &o); err != nil {
		return errResult(err), nil, nil
	}
	if err := model.CheckAdoptedEdit(g.Commitments(), before, &o); err != nil {
		return errResult(err), nil, nil
	}
	// An occurrence has no id until it is materialised below, and the write
	// checks it then.
	if ps := model.Check(&o); !o.IsDerived() && len(ps) > 0 {
		return errResult(apperr.Invalid("%s", ps.Error())), nil, nil
	}
	if err := checkWrite(g, before, &o, src, in.Policy); err != nil {
		return errResult(err), nil, nil
	}
	prev, _ := projection.Version(before)
	o.Timestamp = ts
	address, err := g.Materialise(&o)
	if err != nil {
		return errResult(err), nil, nil
	}
	if err := s.write(g, &o); err != nil {
		return errResult(err), nil, nil
	}
	g.Add(&o)
	out, err := render.Object(&o)
	if err != nil {
		return errResult(err), nil, nil
	}
	out["previous_version"] = prev
	out["projection_changed"] = prev != o.Version
	noteMaterialised(out, address)
	if in.Policy != "" && o.Stability == "firm" {
		out["policy"] = in.Policy
	}
	out["flags"] = s.flagsOn(resolve.NewEnv(s.ws, g, at), o.ID)
	fs := attachFindings(out, g, &o)
	return okResult(fmt.Sprintf("Edited %s (%s -> %s)", o.ID, prev, o.Version) + findingsText(fs)), out, nil
}

type firmIn struct {
	ID     string    `json:"id" jsonschema:"the intention to firm"`
	Policy string    `json:"policy,omitempty" jsonschema:"id of the terminus carrying auto_firm; required when the source carries a harness"`
	Source *sourceIn `json:"source,omitempty"`
}

func (s *Server) intentionFirm(ctx context.Context, req *sdk.CallToolRequest, in firmIn) (*sdk.CallToolResult, any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if req != nil && req.Params != nil && (req.Params.RequestState != "" || len(req.Params.InputResponses) > 0) {
		res, out := s.firmConfirmed(req, in)
		return res, out, nil
	}
	g, err := s.load()
	if err != nil {
		return errResult(err), nil, nil
	}
	before, err := getIntention(g, in.ID)
	if err != nil {
		return errResult(err), nil, nil
	}
	if err := model.CheckNotRetired(before); err != nil {
		return errResult(err), nil, nil
	}
	if before.Stability == "firm" {
		return errResult(apperr.Refused("%s is already firm", before.ID)), nil, nil
	}
	src := s.source(req, in.Source)
	if before.IsTerminus() && in.Policy == "" && src.Harness != "" && !s.opts.NoAsk {
		return s.askToFirm(g, req, before, src), nil, nil
	}
	fu, err := model.CheckFirm(g, before, src, in.Policy)
	if err != nil {
		return errResult(err), nil, nil
	}
	res, out := s.writeFirm(g, before, src, fu)
	if in.Policy != "" && out != nil {
		out["policy"] = in.Policy
	}
	return res, out, nil
}

// firmInput is the id of the one input request intention_firm makes.
const firmInput = "firm"

// askToFirm answers a harness's firm of a tentative terminus. When the client
// can ask its user, the result asks the person to confirm, through a form the
// client shows them (an input request, under multi round-trip requests; the
// SDK sends it as elicitation/create to an older client). The model writes
// none of it and sees only the outcome. Otherwise it is today's refusal.
func (s *Server) askToFirm(g *store.Graph, req *sdk.CallToolRequest, t *model.Intention, src model.Source) *sdk.CallToolResult {
	if !canElicit(req) {
		_, err := model.CheckFirm(g, t, src, "")
		var r *model.Refusal
		if asRefusal(err, &r) {
			if s.canShowView(clientCaps(req)) {
				err = apperr.Refused("%s. This client cannot ask you by elicitation, but it can show you a view in which you firm it yourself: terminus_ask{id: %s} opens it, to be called only once you have asked to firm it", r.Message, t.ID)
			} else {
				err = apperr.Refused("%s. This client cannot ask you directly; firm it with `intentions intention firm %s`", r.Message, t.ID)
			}
		}
		return errResult(err)
	}
	if s.personAuthor() == "" {
		return errResult(apperr.Refused("no author is configured for this server (--author, %s or defaults.source.author in intentions.yaml), so there is no person to ask to firm %s; firm it with `intentions intention firm %s`", EnvAuthor, t.ID, t.ID))
	}
	msg := firmMessage(t)
	ver, err := projection.Version(t)
	if err != nil {
		return errResult(err)
	}
	return &sdk.CallToolResult{
		InputRequests: sdk.InputRequestMap{firmInput: &sdk.ElicitParams{Mode: "form", Message: msg, RequestedSchema: firmSchema}},
		RequestState:  s.signState(firmState{ID: t.ID, Version: ver, Message: digest(msg), Purpose: purposeElicitation}),
	}
}

// firmConfirmed handles the retry carrying the person's answer. Under the
// write lock it verifies the state this server issued, reloads, and firms
// only a terminus still as the person was shown it.
func (s *Server) firmConfirmed(req *sdk.CallToolRequest, in firmIn) (*sdk.CallToolResult, any) {
	st, ok := s.openState(req.Params.RequestState)
	if !ok || st.ID != in.ID || st.Purpose != purposeElicitation || s.opts.NoAsk {
		return errResult(apperr.Refused("the confirmation for %s was not one this server asked for; nothing was written", in.ID)), nil
	}
	er, _ := req.Params.InputResponses[firmInput].(*sdk.ElicitResult)
	if er == nil || er.Action != "accept" || er.Content["firm"] != true {
		return errResult(apperr.Refused("the person did not confirm firming %s; nothing was written", in.ID)), nil
	}
	return s.firmAsShown(st, purposeElicitation)
}

// firmAsShown writes the person's firm of the terminus st names, once they
// have confirmed it through the channel by. Called under the write lock, it
// reloads and firms only a terminus still as the person was shown it.
func (s *Server) firmAsShown(st firmState, by string) (*sdk.CallToolResult, any) {
	author := s.personAuthor()
	if author == "" {
		return errResult(apperr.Refused("no author is configured for this server, so there is no person to firm %s as; nothing was written", st.ID)), nil
	}
	g, err := s.load()
	if err != nil {
		return errResult(err), nil
	}
	changed := apperr.Refused("%s changed while the person was asked; nothing was written. Ask again to show them the terminus as it is now", st.ID)
	t, err := getIntention(g, st.ID)
	if err != nil || t.Retired != nil || t.Stability == "firm" || !t.IsTerminus() {
		return errResult(changed), nil
	}
	// A prose edit leaves the version alone but changes what the person read,
	// so the message must match too.
	if v, err := projection.Version(t); err != nil || v != st.Version || digest(firmMessage(t)) != st.Message {
		return errResult(changed), nil
	}
	src := model.Source{Author: author}
	if _, err := model.CheckFirm(g, t, src, ""); err != nil {
		return errResult(err), nil
	}
	r, out := s.writeFirm(g, t, src, "")
	if out == nil {
		// A nil map in an any is not nil, and would replace the error's
		// structured content with null.
		return r, nil
	}
	out["confirmed_by"] = by
	return r, out
}

// firmMessage is what the person is shown, built from the terminus's file
// alone: nothing the model passed, apart from the id it named, reaches it.
func firmMessage(t *model.Intention) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Firm the terminus %q for %s?", t.Title, t.Subject)
	if d := strings.TrimSpace(t.Description); d != "" {
		b.WriteString(" " + d)
	}
	fmt.Fprintf(&b, " (id %s)\n\nFirming it makes it something every intention of %s can rest on, and only you can make it so.", t.ID, t.Subject)
	if t.AutoFirm != nil {
		fmt.Fprintf(&b, " It is also a policy: an AI harness may then firm, on your behalf, intentions that serve it and meet %s.", policyText(t.AutoFirm))
	}
	if t.AutoSelect != nil {
		fmt.Fprintf(&b, " It is also a policy: an AI harness may then select a time, on your behalf, for intentions that serve it and meet %s.", policyText(t.AutoSelect))
	}
	return b.String()
}

// policyText is a condition in the form intention_add accepts.
func policyText(p *model.Policy) string {
	var terms []string
	if p.MaxDuration != nil {
		terms = append(terms, "max_duration="+p.MaxDuration.String())
	}
	if p.Stability != "" {
		terms = append(terms, "stability="+p.Stability)
	}
	if len(terms) == 0 {
		return "no condition"
	}
	return strings.Join(terms, ",")
}

// firmSchema is the form: one required boolean, firm.
var firmSchema = &jsonschema.Schema{
	Type: "object",
	Properties: map[string]*jsonschema.Schema{
		"firm": {Type: "boolean", Title: "Firm this terminus", Description: "Yes: it is mine, and I make it firm."},
	},
	Required: []string{"firm"},
}

// writeFirm writes before as firm by src and returns the CLI's result.
func (s *Server) writeFirm(g *store.Graph, before *model.Intention, src model.Source, fu string) (*sdk.CallToolResult, map[string]any) {
	o := *before
	o.Stability, o.FirmedUnder, o.Source = "firm", fu, src
	prev, _ := projection.Version(before)
	ts, err := writeTime("")
	if err != nil {
		return errResult(err), nil
	}
	o.Timestamp = ts
	g.ActingAs(src, ts)
	address, err := g.Materialise(&o)
	if err != nil {
		return errResult(err), nil
	}
	if err := s.write(g, &o); err != nil {
		return errResult(err), nil
	}
	out, err := render.Object(&o)
	if err != nil {
		return errResult(err), nil
	}
	out["previous_version"] = prev
	out["source"] = src
	noteMaterialised(out, address)
	fs := attachFindings(out, g, &o)
	return okResult(fmt.Sprintf("Firmed %s (%s -> %s)", o.ID, prev, o.Version) + findingsText(fs)), out
}

type retireIn struct {
	ID           string    `json:"id"`
	Kind         string    `json:"kind" jsonschema:"intentions: fulfilled | abandoned | superseded; availability: retracted | superseded; desires: abandoned | superseded (adopted is written only by desire_adopt)"`
	SupersededBy any       `json:"superseded_by,omitempty" jsonschema:"the replacing object's id; required with kind superseded. On a terminus refined into several, an array of two or more termini of its subject"`
	Reason       string    `json:"reason,omitempty"`
	Timestamp    string    `json:"timestamp,omitempty"`
	Source       *sourceIn `json:"source,omitempty"`
}

func (s *Server) retire(req *sdk.CallToolRequest, in retireIn, want model.Type) (*sdk.CallToolResult, any, error) {
	if in.Kind == "" {
		return errResult(apperr.Usage("kind is required: %s", strings.Join(model.RetirementKinds(want), ", "))), nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	g, err := s.load()
	if err != nil {
		return errResult(err), nil, nil
	}
	obj, err := getObject(g, in.ID)
	if err != nil {
		return errResult(err), nil, nil
	}
	if obj.GetType() != want {
		return errResult(apperr.Usage("%s is a %s, not a %s", in.ID, obj.GetType(), want)), nil, nil
	}
	at, err := now("")
	if err != nil {
		return errResult(err), nil, nil
	}
	ts, err := timestamp(in.Timestamp, at)
	if err != nil {
		return errResult(err), nil, nil
	}
	succ, isList, err := successorsIn(in.SupersededBy)
	if err != nil {
		return errResult(err), nil, nil
	}
	if isList && want != model.TypeIntention {
		return errResult(apperr.Usage("superseded_by on a %s is a single id; only a terminus may be superseded by several", want)), nil, nil
	}
	r := model.Retired{Kind: in.Kind, Reason: in.Reason, Source: s.source(req, in.Source), Timestamp: ts}
	g.ActingAs(r.Source, ts)
	for i := range succ {
		if succ[i], err = g.Refer(succ[i]); err != nil {
			return errResult(err), nil, nil
		}
	}
	r.SetSuccessors(succ)
	if err := model.CheckRetirement(g, obj, r); err != nil {
		return errResult(err), nil, nil
	}
	if o, ok := obj.(*model.Intention); ok {
		if err := query.RefuseRetirement(g, o, r, "intention_edit with stability tentative"); err != nil {
			return errResult(err), nil, nil
		}
	}
	prev, _ := projection.Version(obj)
	var updated model.Object
	switch o := obj.(type) {
	case *model.Desire:
		c := *o
		c.Retired = &r
		c.Timestamp = ts
		updated = &c
	case *model.Intention:
		c := *o
		c.Retired = &r
		c.Timestamp = ts
		updated = &c
	case *model.Availability:
		c := *o
		c.Retired = &r
		c.Timestamp = ts
		updated = &c
	}
	address := ""
	if o, ok := updated.(*model.Intention); ok {
		if address, err = g.Materialise(o); err != nil {
			return errResult(err), nil, nil
		}
	}
	if err := s.write(g, updated); err != nil {
		return errResult(err), nil, nil
	}
	out, err := render.Object(updated)
	if err != nil {
		return errResult(err), nil, nil
	}
	out["previous_version"] = prev
	noteMaterialised(out, address)
	out["retired"] = map[string]any{"kind": in.Kind, "superseded_by": r.SupersededByValue(), "reason": in.Reason}
	var fs []query.Finding
	if o, ok := updated.(*model.Intention); ok && r.SupersededByList != nil {
		if fs = query.SplitResult(g, o); len(fs) > 0 {
			out["findings"] = fs
		}
	}
	return okResult(fmt.Sprintf("Retired %s as %s", updated.GetID(), in.Kind) + findingsText(fs)), out, nil
}

// successorsIn accepts superseded_by as a string or an array of strings,
// and says whether it was an array. An array of one is one successor.
func successorsIn(v any) ([]string, bool, error) {
	switch t := v.(type) {
	case nil:
		return nil, false, nil
	case string:
		if Clean(t) == "" {
			return nil, false, nil
		}
		return []string{Clean(t)}, false, nil
	case []any:
		out := make([]string, 0, len(t))
		for i, e := range t {
			id, ok := e.(string)
			if !ok || Clean(id) == "" {
				return nil, false, apperr.Usage("superseded_by[%d] must be an id", i)
			}
			out = append(out, Clean(id))
		}
		return out, true, nil
	}
	return nil, false, apperr.Usage("superseded_by must be an id or an array of ids")
}

func (s *Server) intentionRetire(ctx context.Context, req *sdk.CallToolRequest, in retireIn) (*sdk.CallToolResult, any, error) {
	return s.retire(req, in, model.TypeIntention)
}

type showIn struct {
	ID  string `json:"id"`
	Now string `json:"now,omitempty" jsonschema:"RFC 3339; the instant the check runs at (default now)"`
}

func (s *Server) intentionShow(ctx context.Context, req *sdk.CallToolRequest, in showIn) (*sdk.CallToolResult, any, error) {
	g, err := s.ws.Load()
	if err != nil {
		return errResult(err), nil, nil
	}
	o, err := getIntention(g, in.ID)
	if err != nil {
		return errResult(err), nil, nil
	}
	at, err := now(in.Now)
	if err != nil {
		return errResult(err), nil, nil
	}
	out, err := render.Object(o)
	if err != nil {
		return errResult(err), nil, nil
	}
	resolved := []map[string]any{}
	for _, r := range o.Serves {
		entry := map[string]any{"id": r.ID, "role": r.Role}
		if t, ok := g.Get(r.ID); ok {
			if ti, ok := t.(*model.Intention); ok {
				entry["title"] = ti.Title
				if ti.Retired != nil {
					entry["retired"] = ti.Retired.Kind
				}
			}
		} else {
			entry["missing"] = true
		}
		resolved = append(resolved, entry)
	}
	out["serves_resolved"] = resolved
	if ld := g.Loaded[o.ID]; ld != nil && len(ld.Problems) > 0 {
		out["problems"] = ld.Problems
	}
	out["flags"] = s.flagsOn(resolve.NewEnv(s.ws, g, at), o.ID)
	return okResult(fmt.Sprintf("%s %s (%s)", o.ID, o.Title, o.Stability)), out, nil
}

type listIn struct {
	Subject        string `json:"subject,omitempty"`
	Activity       string `json:"activity,omitempty"`
	Stability      string `json:"stability,omitempty"`
	Recurring      bool   `json:"recurring,omitempty"`
	Placed         bool   `json:"placed,omitempty"`
	Unplaced       bool   `json:"unplaced,omitempty"`
	InstancesOf    string `json:"instances_of,omitempty"`
	Retired        bool   `json:"retired,omitempty" jsonschema:"list retired intentions instead of active"`
	External       string `json:"external,omitempty" jsonschema:"the intention whose calendar hold has this uid, retired or not: ask before importing an event, and import nothing that matches"`
	ExternalSystem string `json:"external_system,omitempty" jsonschema:"narrow external to icalendar or jscalendar"`
}

func (s *Server) intentionList(ctx context.Context, req *sdk.CallToolRequest, in listIn) (*sdk.CallToolResult, any, error) {
	g, err := s.ws.Load()
	if err != nil {
		return errResult(err), nil, nil
	}
	if in.ExternalSystem != "" && in.External == "" {
		return errResult(apperr.Usage("external_system narrows external; give the uid in external")), nil, nil
	}
	var items []*model.Intention
	for _, o := range g.Intentions() {
		// A hold lookup finds the holder retired or not.
		if in.External != "" {
			if !o.HoldsUID(in.External, in.ExternalSystem) {
				continue
			}
		} else if (o.Retired != nil) != in.Retired {
			continue
		}
		if (in.Subject != "" && o.Subject != in.Subject) || (in.Activity != "" && o.Activity != in.Activity) || (in.Stability != "" && o.Stability != in.Stability) {
			continue
		}
		if (in.Recurring && !o.IsRecurring()) || (in.Placed && o.Placement == nil) || (in.Unplaced && o.Placement != nil) || (in.InstancesOf != "" && o.InstanceOf() != in.InstancesOf) {
			continue
		}
		items = append(items, o)
	}
	list, err := render.Objects(items)
	if err != nil {
		return errResult(err), nil, nil
	}
	return okResult(fmt.Sprintf("%d intentions", len(list))), map[string]any{"intentions": list, "count": len(list)}, nil
}
