package cli

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/nodelogicau/intentions-cli/internal/model"
)

func monthPath(t *testing.T, id string) string {
	t.Helper()
	m, ok := model.MonthOf(id)
	typ, known := model.TypeOfID(id)
	if !ok || !known {
		t.Fatalf("%s has no month", id)
	}
	return typ.Dir() + "/" + m + "/" + id + ".yaml"
}

// tree is every file under the workspace with its content.
func tree(t *testing.T, ws string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.Walk(ws, func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		rel, _ := filepath.Rel(ws, p)
		out[filepath.ToSlash(rel)] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func sameTree(t *testing.T, what string, a, b map[string]string) {
	t.Helper()
	for k := range a {
		if b[k] != a[k] {
			t.Errorf("%s changed or removed %s", what, k)
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			t.Errorf("%s created %s", what, k)
		}
	}
}

// weekly is a workspace holding a firm terminus, Tuesday supply, and a
// Tuesday recurring intention from 2026-09-01.
func weekly(t *testing.T, ws string) (term, rec string) {
	t.Helper()
	term = addIntention(t, ws, "--title", "being someone who writes").str("id")
	mustOK(t, run(t, ws, "", "intention", "firm", term), "firm")
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", ada, "--capacity", "PT3H", "--calendar", "2026-09/2026-12", "--clock", "09:00/12:00", "--cadence", "FREQ=WEEKLY;BYDAY=TU"), "supply")
	rec = addIntention(t, ws, "--title", "Pages", "--duration", "PT1H", "--calendar", "2026-09-01/2026-12", "--cadence", "FREQ=WEEKLY;BYDAY=TU", "--serves", term+":for-the-sake-of").str("id")
	return term, rec
}

func addresses(r result) []string {
	var out []string
	l, _ := r.json["entries"].([]any)
	for _, e := range l {
		if id := e.(map[string]any)["id"].(string); strings.Contains(id, "@") {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

func occurrence(t *testing.T, r result, day string) map[string]any {
	t.Helper()
	for _, e := range r.json["occurrences"].([]any) {
		if m := e.(map[string]any); m["occurrence"] == day {
			return m
		}
	}
	return nil
}

func TestReadsDeriveAndWriteNothing(t *testing.T) {
	ws := initWS03(t)
	_, rec := weekly(t, ws)
	before := tree(t, ws)
	at := rec + "@2026-09-22"

	u := mustOK(t, run(t, ws, "", "unresolved", "--now", rnow), "unresolved")
	got := addresses(u)
	if len(got) < 4 || len(got) > 5 || u.json["count"] != float64(len(got)) {
		t.Errorf("about four weeks of Tuesdays should be listed: %v", got)
	}
	for _, e := range u.json["entries"].([]any) {
		if e.(map[string]any)["status"] != "ready" {
			t.Errorf("status: %v", e)
		}
	}
	o := mustOK(t, run(t, ws, "", "occurrences", "--now", rnow), "occurrences")
	if o.json["count"] != float64(len(got)) || occurrence(t, o, "2026-09-22")["address"] != at {
		t.Errorf("occurrences: %v", o.json)
	}
	r := mustOK(t, run(t, ws, "", "resolve", at, "--now", rnow), "resolve")
	if r.str("intention") != at || r.json["candidates_considered"].(float64) == 0 || len(r.json["generated"].([]any)) != 0 {
		t.Errorf("resolve: %v", r.json)
	}
	mustOK(t, run(t, ws, "", "check", "--now", rnow), "check")
	mustOK(t, run(t, ws, "", "check", at, "--now", rnow), "check one")
	s := mustOK(t, run(t, ws, "", "intention", "show", at, "--now", rnow), "show")
	if s.str("id") != at || s.json["derived"] != true || s.json["path"] != nil {
		t.Errorf("show: %v", s.json)
	}
	mustOK(t, run(t, ws, "", "show", at), "generic show")
	mustOK(t, run(t, ws, "", "bounds", at), "bounds")
	mustOK(t, run(t, ws, "", "version-of", at), "version-of")
	if l := mustOK(t, run(t, ws, "", "intention", "list"), "list"); strings.Contains(l.stdout, "@2026") {
		t.Error("intention list shows something with no file")
	}
	mustOK(t, run(t, ws, "", "validate"), "validate")
	if g := run(t, ws, "", "generate", "--now", rnow); g.code != 2 || !strings.Contains(errMsg(g), "occurrences") {
		t.Errorf("generate: %d %s", g.code, errMsg(g))
	}
	sameTree(t, "a read", before, tree(t, ws))
}

func TestAnActWritesTheInstance(t *testing.T) {
	ws := initWS03(t)
	term, rec := weekly(t, ws)
	day := func(d string) string { return rec + "@" + d }

	// Placing one, with the record naming its id.
	s := mustOK(t, run(t, ws, "", "select", day("2026-09-22"), "--candidate", "1", "--now", rnow), "select")
	in := s.json["intention"].(map[string]any)
	id := in["id"].(string)
	if s.str("materialised") != day("2026-09-22") || in["occurrence"] != "2026-09-22" || in["placement"] == nil || s.json["resolution"].(map[string]any)["intention"] != id {
		t.Fatalf("select: %v", s.json)
	}
	if f := readFile(t, ws, monthPath(t, id)); !strings.Contains(f, "\ntimestamp: "+rnow+"\n") {
		t.Errorf("the instance should carry the act's time:\n%s", f)
	}
	// The address now names the instance, and a second act edits it.
	if sh := mustOK(t, run(t, ws, "", "intention", "show", day("2026-09-22")), "show"); sh.str("id") != id {
		t.Errorf("address should name the instance: %v", sh.str("id"))
	}

	// Moving one: no second occasion on the day it left.
	e := mustOK(t, run(t, ws, "", "intention", "edit", day("2026-09-29"), "--calendar", "2026-09-30", "--now", rnow), "edit")
	if e.obj()["occurrence"] != "2026-09-29" || e.str("materialised") != day("2026-09-29") || strings.Contains(e.str("id"), "@") {
		t.Errorf("edit: %v", e.json)
	}
	again := mustOK(t, run(t, ws, "", "intention", "edit", day("2026-09-29"), "--duration", "PT30M", "--now", rnow), "edit again")
	if again.str("id") != e.str("id") || again.json["materialised"] != nil {
		t.Errorf("second edit should reach the same instance: %v", again.json)
	}

	// Skipping one, and marking a past one done.
	sk := mustOK(t, run(t, ws, "", "intention", "retire", day("2026-10-06"), "--kind", "abandoned", "--now", rnow), "skip")
	mustOK(t, run(t, ws, "", "intention", "retire", day("2026-09-01"), "--kind", "fulfilled", "--now", rnow), "done")
	u := mustOK(t, run(t, ws, "", "unresolved", "--now", rnow), "unresolved")
	for _, a := range addresses(u) {
		for _, d := range []string{"2026-09-22", "2026-09-29", "2026-10-06", "2026-09-01"} {
			if a == day(d) {
				t.Errorf("%s derived beside its instance", a)
			}
		}
	}
	o := mustOK(t, run(t, ws, "", "occurrences", "--from", "2026-09", "--to", "2026-10", "--now", rnow), "occurrences")
	if o.json["count"] != 9.0 || occurrence(t, o, "2026-10-06")["retired"] != "abandoned" || occurrence(t, o, "2026-10-06")["instance"] != sk.str("id") || occurrence(t, o, "2026-09-22")["placement"] == nil || occurrence(t, o, "2026-10-13")["instance"] != nil {
		t.Errorf("mixed listing: %v", o.json)
	}

	// Referring to one from another object, by either kind of reference.
	rel := addIntention(t, ws, "--title", "Type them up", "--duration", "PT1H", "--relative", day("2026-10-13")+":FINISHTOSTART", "--calendar", "2026-10", "--serves", day("2026-10-20")+":in-order-to")
	if f := readFile(t, ws, rel.str("path")); strings.Contains(f, "@2026") {
		t.Errorf("an address reached a file:\n%s", f)
	}
	// Firming by the person.
	fm := mustOK(t, run(t, ws, "", "intention", "firm", day("2026-10-27")), "firm")
	if fm.obj()["stability"] != "firm" || strings.Contains(fm.str("id"), "@") {
		t.Errorf("firm: %v", fm.json)
	}
	// An edit of the rule reaches what nobody acted on, and no instance.
	mustOK(t, run(t, ws, "", "intention", "edit", rec, "--duration", "PT45M"), "edit rule")
	if d := mustOK(t, run(t, ws, "", "intention", "show", day("2026-11-03")), "show").obj()["duration"]; d != "PT45M" {
		t.Errorf("untouched occurrence: %v", d)
	}
	if d := mustOK(t, run(t, ws, "", "intention", "show", fm.str("id")), "show").obj()["duration"]; d != "PT1H" {
		t.Errorf("instance: %v", d)
	}
	mustOK(t, run(t, ws, "", "validate"), "validate")
	if r := run(t, ws, "", "index", "--check"); r.code != 0 {
		t.Errorf("index drift: %s", r.stdout)
	}
	_ = term
}

func TestRefusedActWritesNothing(t *testing.T) {
	ws := initWS03(t)
	_, rec := weekly(t, ws)
	before := tree(t, ws)
	for name, args := range map[string][]string{
		"harness firms":    {"intention", "firm", rec + "@2026-09-22", "--harness", "claude-code"},
		"not in the rule":  {"intention", "retire", rec + "@2026-09-23", "--kind", "abandoned"},
		"before its start": {"intention", "retire", rec + "@2026-08-25", "--kind", "abandoned"},
		"bad candidate":    {"select", rec + "@2026-09-22", "--candidate", "9999", "--now", rnow},
		"refers then bad":  {"intention", "add", "--title", "X", "--duration", "PT1H", "--calendar", "2026-10", "--serves", rec + "@2026-09-22:for-the-sake-of"},
		"serves itself":    {"intention", "edit", rec + "@2026-09-22", "--serves", rec + "@2026-09-22:in-order-to"},
		"open start":       {"intention", "edit", rec, "--calendar", "../2026-12"},
		"no such rule":     {"resolve", "int_01a06d10-4c2e-7a91-b3f0-2d8e1a7c5b44@2026-09-22"},
	} {
		if r := run(t, ws, "", args...); r.code == 0 {
			t.Errorf("%s: accepted: %s", name, r.stdout)
		}
		sameTree(t, name, before, tree(t, ws))
	}
	if r := run(t, ws, "", "intention", "retire", rec+"@2026-09-23", "--kind", "abandoned"); !strings.Contains(errMsg(r), "BYDAY=TU") {
		t.Errorf("the refusal should name the rule: %s", errMsg(r))
	}
	// A retired rule and a habit have none.
	mustOK(t, run(t, ws, "", "intention", "edit", rec, "--habit"), "habit")
	if r := run(t, ws, "", "resolve", rec+"@2026-09-22", "--now", rnow); r.code != 2 || !strings.Contains(errMsg(r), "habit") {
		t.Errorf("habit: %d %s", r.code, errMsg(r))
	}
	if u := mustOK(t, run(t, ws, "", "unresolved", "--now", rnow), "unresolved"); u.json["count"] != 0.0 {
		t.Errorf("a habit is listed: %v", u.json)
	}
	mustOK(t, run(t, ws, "", "intention", "edit", rec, "--clear-habit"), "clear")
	mustOK(t, run(t, ws, "", "intention", "retire", rec, "--kind", "abandoned"), "retire rule")
	if r := run(t, ws, "", "select", rec+"@2026-09-22", "--candidate", "1", "--now", rnow); r.code != 2 || !strings.Contains(errMsg(r), "retired") {
		t.Errorf("retired rule: %d %s", r.code, errMsg(r))
	}
}

func TestAcknowledgingAnOccurrence(t *testing.T) {
	ws := initWS03(t)
	term, rec := weekly(t, ws)
	// The one three-hour occasion on the 22nd cannot hold both.
	mustOK(t, run(t, ws, "", "intention", "edit", rec, "--duration", "PT2H"), "longer")
	a := addIntention(t, ws, "--title", "Edit chapter", "--duration", "PT2H", "--calendar", "2026-09-22", "--serves", term+":for-the-sake-of").str("id")
	at := rec + "@2026-09-22"
	flagged := func() (on map[string]any) {
		for _, f := range mustOK(t, run(t, ws, "", "check", "--now", rnow), "check").json["flags"].([]any) {
			if m := f.(map[string]any); m["subject"] == a {
				on = m
			}
		}
		return on
	}
	f := flagged()
	if f == nil || f["kind"] != "intention-inconsistency" || f["counterpart"] != at {
		t.Fatalf("flag: %v", f)
	}
	k := mustOK(t, run(t, ws, "", "acknowledge", a, "--kind", "intention-inconsistency", "--counterpart", at, "--now", rnow), "acknowledge")
	ack := k.json["acknowledgement"].(map[string]any)
	cp := ack["counterpart"].(string)
	if strings.Contains(cp, "@") || ack["counterpart_version"] != f["counterpart_version"] {
		t.Errorf("acknowledgement: %v, flag %v", ack, f)
	}
	if strings.Contains(readFile(t, ws, monthPath(t, a)), "@2026") || !strings.Contains(readFile(t, ws, monthPath(t, cp)), "2026-09-22") {
		t.Error("the counterpart should be an instance named by id")
	}
	if f := flagged(); f != nil {
		t.Errorf("still flagged: %v", f)
	}
}

func TestFortnightKeepsItsStart(t *testing.T) {
	ws := initWS03(t)
	term := addIntention(t, ws, "--title", "being at home in a garden").str("id")
	mustOK(t, run(t, ws, "", "intention", "firm", term), "firm")
	rec := addIntention(t, ws, "--title", "Water the plants", "--duration", "PT2H", "--calendar", "2026-09-19/..", "--cadence", "FREQ=WEEKLY;INTERVAL=2;BYDAY=SA", "--serves", term+":for-the-sake-of").str("id")
	for _, at := range []string{"2026-09-20T00:00:00Z", "2026-09-28T00:00:00Z"} {
		var days []string
		for _, e := range mustOK(t, run(t, ws, "", "occurrences", "--recurring", rec, "--to", "2026-10-31", "--now", at), "occurrences").json["occurrences"].([]any) {
			days = append(days, e.(map[string]any)["occurrence"].(string))
		}
		if got := strings.Join(days, " "); got != "2026-10-03 2026-10-17 2026-10-31" {
			t.Errorf("at %s: %s", at, got)
		}
	}
}

func TestMigrateToZeroThree(t *testing.T) {
	ws := initWS02(t)
	term, rec := weekly(t, ws)
	g := mustOK(t, run(t, ws, "", "generate", "--horizon", "P6W", "--now", rnow), "generate")
	byDay := map[string]string{}
	for _, c := range g.json["created"].([]any) {
		m := c.(map[string]any)
		byDay[m["occurrence"].(string)] = m["id"].(string)
	}
	total := len(byDay)
	if total < 5 {
		t.Fatalf("generated: %v", byDay)
	}
	mustOK(t, run(t, ws, "", "select", byDay["2026-09-22"], "--candidate", "1", "--now", rnow), "place")
	mustOK(t, run(t, ws, "", "intention", "retire", byDay["2026-09-29"], "--kind", "abandoned"), "retire")
	mustOK(t, run(t, ws, "", "intention", "edit", byDay["2026-10-06"], "--duration", "PT2H"), "edit")
	addIntention(t, ws, "--title", "Type up", "--duration", "PT1H", "--calendar", "2026-10", "--relative", byDay["2026-10-13"]+":FINISHTOSTART", "--serves", term+":for-the-sake-of")
	before := tree(t, ws)

	// Refused while a rule has no start, writing nothing.
	recFile := "intentions/" + rec + ".yaml"
	open := strings.Replace(before[recFile], "calendar: 2026-09-01/2026-12", "calendar: ../2026-12", 1)
	if open == before[recFile] {
		t.Fatal("fixture")
	}
	_ = os.WriteFile(filepath.Join(ws, recFile), []byte(open), 0o644)
	if r := run(t, ws, "", "migrate"); r.code != 2 || !strings.Contains(errMsg(r), rec) || !strings.Contains(errMsg(r), "start") {
		t.Errorf("open start: %d %s", r.code, errMsg(r))
	}
	_ = os.WriteFile(filepath.Join(ws, recFile), []byte(before[recFile]), 0o644)

	// Checks write nothing.
	c := mustOK(t, run(t, ws, "", "migrate", "--check", "--prune"), "check")
	if n := len(c.json["pruned"].([]any)); n != total-4 || c.json["instances_kept"] != 4.0 || c.json["applied"] != false || c.json["version_controlled"] != false {
		t.Errorf("check: %v", c.json)
	}
	sameTree(t, "--check", before, tree(t, ws))

	// The default keeps every instance and changes no content.
	plain := filepath.Join(t.TempDir(), "copy")
	if err := os.CopyFS(plain, os.DirFS(ws)); err != nil {
		t.Fatal(err)
	}
	m := mustOK(t, run(t, plain, "", "migrate"), "migrate")
	if len(m.json["pruned"].([]any)) != 0 || m.json["applied"] != true {
		t.Errorf("default migration: %v", m.json)
	}
	after := tree(t, plain)
	if len(after) != len(before) {
		t.Errorf("files: %d, was %d", len(after), len(before))
	}
	for p, b := range before {
		if strings.Count(p, "/") == 1 {
			if after[monthPath(t, strings.TrimSuffix(filepath.Base(p), ".yaml"))] != b {
				t.Errorf("%s moved with its content changed", p)
			}
		}
	}

	// Pruning lists first, deletes only what says nothing, and brings the
	// same days back as occurrences.
	p := mustOK(t, run(t, ws, "", "migrate", "--prune"), "prune")
	if !strings.Contains(p.stderr, "deleting") || !strings.Contains(p.stderr, "not under version control") {
		t.Errorf("list: %q", p.stderr)
	}
	for d, id := range byDay {
		_, err := os.Stat(filepath.Join(ws, monthPath(t, id)))
		keep := d == "2026-09-22" || d == "2026-09-29" || d == "2026-10-06" || d == "2026-10-13"
		if (err == nil) != keep {
			t.Errorf("%s: kept %v, want %v", d, err == nil, keep)
		}
	}
	mustOK(t, run(t, ws, "", "validate"), "validate")
	if r := run(t, ws, "", "index", "--check"); r.code != 0 {
		t.Errorf("index drift: %s", r.stdout)
	}
	if o := mustOK(t, run(t, ws, "", "occurrences", "--to", "2026-10-24", "--now", rnow), "occurrences"); occurrence(t, o, "2026-10-20") == nil || occurrence(t, o, "2026-10-20")["instance"] != nil {
		t.Errorf("a pruned day should be computed: %v", o.json)
	}
	if r := run(t, ws, "", "migrate", "--prune"); r.code != 2 {
		t.Errorf("prune on 0.3: %d", r.code)
	}
}

func TestMisplacedFiles(t *testing.T) {
	ws := initWS03(t)
	_, rec := weekly(t, ws)
	id := mustOK(t, run(t, ws, "", "select", rec+"@2026-09-22", "--candidate", "1", "--now", rnow), "select").json["intention"].(map[string]any)["id"].(string)
	right, flat := filepath.Join(ws, monthPath(t, id)), filepath.Join(ws, "intentions", id+".yaml")
	hasCode := func(code string) string {
		r := run(t, ws, "", "validate")
		for _, f := range r.json["findings"].([]any) {
			if m := f.(map[string]any); m["code"] == code && m["severity"] == "error" && r.code == 4 {
				return m["message"].(string)
			}
		}
		t.Errorf("no %s error: %s", code, r.stdout)
		return ""
	}
	// Moved to the old path: an error, and still read.
	if err := os.Rename(right, flat); err != nil {
		t.Fatal(err)
	}
	if m := hasCode("misplaced_file"); !strings.Contains(m, "migrate") || !strings.Contains(m, monthPath(t, id)) {
		t.Errorf("message: %s", m)
	}
	if s := mustOK(t, run(t, ws, "", "show", id), "show"); s.obj()["placement"] == nil {
		t.Error("misplaced file not read")
	}
	m := mustOK(t, run(t, ws, "", "migrate"), "migrate")
	if m.json["applied"] != true || len(m.json["moved"].([]any)) != 1 {
		t.Errorf("migrate: %v", m.json)
	}
	mustOK(t, run(t, ws, "", "validate"), "validate")
	if m := mustOK(t, run(t, ws, "", "migrate"), "migrate again"); m.json["applied"] != false {
		t.Errorf("second run: %v", m.json)
	}
	// A write moves it as well.
	_ = os.Rename(right, flat)
	mustOK(t, run(t, ws, "", "intention", "edit", id, "--title", "Morning pages"), "edit misplaced")
	if _, err := os.Stat(flat); !os.IsNotExist(err) {
		t.Error("the edit left two files")
	}
	// Two copies that differ: the one at the month path is read, and migrate
	// will not choose.
	b := readFileAt(t, right)
	_ = os.WriteFile(flat, []byte(strings.Replace(b, "Morning pages", "Older", 1)), 0o644)
	hasCode("duplicate_file")
	if s := mustOK(t, run(t, ws, "", "show", id), "show"); s.obj()["title"] != "Morning pages" {
		t.Errorf("read the wrong copy: %v", s.obj()["title"])
	}
	mustOK(t, run(t, ws, "", "intention", "edit", id, "--title", "Pages again"), "edit beside a copy")
	if _, err := os.Stat(flat); err != nil {
		t.Error("an edit deleted a copy that differs")
	}
	if r := run(t, ws, "", "migrate"); r.code != 2 || !strings.Contains(errMsg(r), "different content") {
		t.Errorf("clash: %d %s", r.code, errMsg(r))
	}
	// Neither at the month path: the workspace is not read.
	other := filepath.Join(ws, "intentions", "2020-01")
	_ = os.MkdirAll(other, 0o755)
	_ = os.Rename(right, filepath.Join(other, id+".yaml"))
	if r := run(t, ws, "", "unresolved", "--now", rnow); r.code == 0 {
		t.Error("read a workspace with no copy at the right path")
	}
	_ = os.Remove(filepath.Join(other, id+".yaml"))
	_ = os.Remove(flat)
	_ = os.WriteFile(filepath.Join(ws, "intentions", "int_handmade.yaml"), []byte(strings.Replace(b, id, "int_handmade", 1)), 0o644)
	hasCode("id_no_month")
}

func TestRuleMovedUnderAnInstance(t *testing.T) {
	ws := initWS03(t)
	_, rec := weekly(t, ws)
	id := mustOK(t, run(t, ws, "", "select", rec+"@2026-09-22", "--candidate", "1", "--now", rnow), "select").json["intention"].(map[string]any)["id"].(string)
	mustOK(t, run(t, ws, "", "intention", "edit", rec, "--cadence", "FREQ=WEEKLY;BYDAY=WE"), "move the rule")
	v := mustOK(t, run(t, ws, "", "validate"), "validate")
	found := false
	for _, f := range v.json["findings"].([]any) {
		m := f.(map[string]any)
		found = found || (m["code"] == "occurrence_not_yielded" && m["id"] == id && m["severity"] == "info")
	}
	if !found {
		t.Errorf("no finding: %v", v.json["findings"])
	}
}

func TestMigrateFinishesAnInterruptedRun(t *testing.T) {
	ws := initWS02(t)
	term, rec := weekly(t, ws)
	g := mustOK(t, run(t, ws, "", "generate", "--horizon", "P3W", "--now", rnow), "generate")
	inst := g.json["created"].([]any)[0].(map[string]any)["id"].(string)
	ref := addIntention(t, ws, "--title", "Type up", "--duration", "PT1H", "--calendar", "2026-10", "--relative", inst+":FINISHTOSTART", "--serves", term+":for-the-sake-of").str("id")
	// The run stopped after moving the object that refers to the instance.
	to := filepath.Join(ws, monthPath(t, ref))
	_ = os.MkdirAll(filepath.Dir(to), 0o755)
	if err := os.Rename(filepath.Join(ws, "intentions", ref+".yaml"), to); err != nil {
		t.Fatal(err)
	}
	m := mustOK(t, run(t, ws, "", "migrate", "--prune"), "migrate")
	if len(m.json["pruned"].([]any)) == 0 || m.json["instances_kept"] != 1.0 {
		t.Errorf("the reference should still keep its instance: %v", m.json)
	}
	for _, id := range []string{term, rec, inst, ref} {
		readFile(t, ws, monthPath(t, id))
	}
	mustOK(t, run(t, ws, "", "validate"), "validate")
}

func TestPruneKeepsARetiredTwin(t *testing.T) {
	ws := initWS02(t)
	weekly(t, ws)
	g := mustOK(t, run(t, ws, "", "generate", "--horizon", "P1W", "--now", rnow), "generate")
	id := g.json["created"].([]any)[0].(map[string]any)["id"].(string)
	b := readFile(t, ws, "intentions/"+id+".yaml")
	twin := model.MintID(model.TypeIntention)
	_ = os.WriteFile(filepath.Join(ws, "intentions", twin+".yaml"), []byte(strings.Replace(b, id, twin, 1)), 0o644)
	mustOK(t, run(t, ws, "", "intention", "retire", twin, "--kind", "abandoned"), "retire twin")
	if m := mustOK(t, run(t, ws, "", "migrate", "--check", "--prune"), "check"); len(m.json["pruned"].([]any)) != 0 {
		t.Errorf("pruning would leave the day skipped: %v", m.json["pruned"])
	}
}
