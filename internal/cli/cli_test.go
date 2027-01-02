package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nodelogicau/intentions-cli/internal/model"
)

const (
	ada = "https://example.com/people/ada"
	now = "2026-09-04T09:00:00Z"
)

type result struct {
	code           int
	stdout, stderr string
	json           map[string]any
}

func (r result) str(key string) string {
	v, _ := r.json[key].(string)
	return v
}

func (r result) obj() map[string]any {
	m, _ := r.json["object"].(map[string]any)
	return m
}

// run drives the CLI in-process with --json and a fixed clock.
func run(t *testing.T, ws string, stdin string, args ...string) result {
	t.Helper()
	full := append([]string{"--json"}, args...)
	if ws != "" {
		full = append(full, "--workspace", ws)
	}
	var out, errb bytes.Buffer
	code := Execute(full, strings.NewReader(stdin), &out, &errb, func() bool { return stdin == "" })
	r := result{code: code, stdout: out.String(), stderr: errb.String()}
	if out.Len() > 0 {
		_ = json.Unmarshal(out.Bytes(), &r.json)
	}
	if errb.Len() > 0 && code != 0 && out.Len() == 0 {
		var e map[string]any
		if json.Unmarshal(errb.Bytes(), &e) == nil {
			r.json = e
		}
	}
	return r
}

// text drives the CLI without --json.
func text(t *testing.T, ws string, args ...string) result {
	t.Helper()
	full := append([]string{}, args...)
	if ws != "" {
		full = append(full, "--workspace", ws)
	}
	var out, errb bytes.Buffer
	code := Execute(full, strings.NewReader(""), &out, &errb, func() bool { return true })
	return result{code: code, stdout: out.String(), stderr: errb.String()}
}

func initWS(t *testing.T, extra ...string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "planning")
	args := append([]string{"init", dir, "--author", ada, "--subject", ada, "--timezone", "Australia/Melbourne"}, extra...)
	r := run(t, "", "", args...)
	if r.code != 0 {
		t.Fatalf("init: %d %s %s", r.code, r.stdout, r.stderr)
	}
	// The suite exercises the 0.1 rules and shapes; the 0.2 tests use initWS02.
	cfgPath := filepath.Join(dir, "intentions.yaml")
	cfg, _ := os.ReadFile(cfgPath)
	_ = os.WriteFile(cfgPath, []byte(strings.Replace(string(cfg), "format: "+model.Format, "format: "+model.Format01, 1)), 0o644)
	return dir
}

// initWS02 is initWS under intentions/0.2, where instances are generated.
func initWS02(t *testing.T, extra ...string) string {
	t.Helper()
	dir := initWS03(t, extra...)
	cfgPath := filepath.Join(dir, "intentions.yaml")
	cfg, _ := os.ReadFile(cfgPath)
	_ = os.WriteFile(cfgPath, []byte(strings.Replace(string(cfg), "format: "+model.Format, "format: "+model.Format02, 1)), 0o644)
	ixPath := filepath.Join(dir, "index.yaml")
	ix, _ := os.ReadFile(ixPath)
	_ = os.WriteFile(ixPath, []byte(strings.Replace(string(ix), model.Format, model.Format02, 1)), 0o644)
	return dir
}

// initWS03 is a workspace as init writes it, intentions/0.3.
func initWS03(t *testing.T, extra ...string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "planning")
	args := append([]string{"init", dir, "--author", ada, "--subject", ada, "--timezone", "Australia/Melbourne"}, extra...)
	r := run(t, "", "", args...)
	if r.code != 0 {
		t.Fatalf("init: %d %s %s", r.code, r.stdout, r.stderr)
	}
	return dir
}

func mustOK(t *testing.T, r result, what string) result {
	t.Helper()
	if r.code != 0 {
		t.Fatalf("%s: exit %d\nstdout: %s\nstderr: %s", what, r.code, r.stdout, r.stderr)
	}
	return r
}

func errMsg(r result) string {
	e, _ := r.json["error"].(map[string]any)
	m, _ := e["message"].(string)
	return m
}

func readFile(t *testing.T, ws, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(ws, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func addIntention(t *testing.T, ws string, args ...string) result {
	t.Helper()
	full := append([]string{"intention", "add", "--now", now}, args...)
	return mustOK(t, run(t, ws, "", full...), "intention add "+strings.Join(args, " "))
}

// --- cli-interface ---------------------------------------------------------

func TestJSONContractAndExitCodes(t *testing.T) {
	ws := initWS(t)
	r := run(t, ws, "", "version")
	if r.code != 0 || r.str("format") != "intentions/0.3" || r.stderr != "" {
		t.Errorf("version: %+v", r)
	}
	// Failure in JSON mode: stdout empty, stderr one object.
	r = run(t, ws, "", "show", "int_does-not-exist")
	if r.code != 3 || r.stdout != "" || errMsg(r) == "" {
		t.Errorf("not found: %+v", r)
	}
	// Missing required flag.
	r = run(t, ws, "", "intention", "add")
	if r.code != 2 || !strings.Contains(errMsg(r), "--title") {
		t.Errorf("missing title: %+v", r)
	}
	// No workspace.
	t.Setenv(EnvWorkspace(), "")
	empty := t.TempDir()
	var out, errb bytes.Buffer
	code := Execute([]string{"--json", "--workspace", empty, "intention", "list"}, strings.NewReader(""), &out, &errb, func() bool { return true })
	if code != 5 {
		t.Errorf("no workspace: %d %s", code, errb.String())
	}
	// Refused write exits 2 with a refused code.
	r = run(t, ws, "", "intention", "add", "--title", "x", "--activity", "Deep Work")
	if r.code != 2 {
		t.Errorf("refused: %+v", r)
	}
	// Text mode error goes to stderr.
	tr := text(t, ws, "show", "int_nope")
	if tr.code != 3 || !strings.HasPrefix(tr.stderr, "error:") {
		t.Errorf("text error: %+v", tr)
	}
}

func EnvWorkspace() string { return "INTENTIONS_WORKSPACE" }

func TestStdinAndAttribution(t *testing.T) {
	ws := initWS(t)
	r := mustOK(t, run(t, ws, "Two lines\nof prose\n", "intention", "add", "--title", "X", "--description-file", "-", "--now", now), "stdin")
	if r.obj()["description"] != "Two lines\nof prose\n" {
		t.Errorf("description: %v", r.obj()["description"])
	}
	// Harness drafts on the default author's behalf.
	r = addIntention(t, ws, "--title", "Y", "--harness", "claude", "--model", "claude-fable-5-1")
	src := r.obj()["source"].(map[string]any)
	if src["author"] != ada || src["harness"] != "claude" || src["model"] != "claude-fable-5-1" {
		t.Errorf("source: %v", src)
	}
	body := readFile(t, ws, r.str("path"))
	if !strings.Contains(body, "timestamp: 2026-09-04T09:00:00Z") {
		t.Errorf("timestamp from --now missing:\n%s", body)
	}
	// Environment attribution.
	t.Setenv(EnvHarness, "copilot")
	r = addIntention(t, ws, "--title", "Z")
	if r.obj()["source"].(map[string]any)["harness"] != "copilot" {
		t.Errorf("env harness: %v", r.obj()["source"])
	}
	t.Setenv(EnvHarness, "")
	// No author anywhere.
	org := filepath.Join(t.TempDir(), "org")
	mustOK(t, run(t, "", "", "init", org, "--author", "https://example.com/org"), "org init")
	cfg := readFile(t, org, "intentions.yaml")
	cfg = strings.Replace(cfg, "    author: https://example.com/org\n", "", 1)
	_ = os.WriteFile(filepath.Join(org, "intentions.yaml"), []byte(cfg), 0o644)
	r = run(t, org, "", "intention", "add", "--title", "X", "--subject", ada, "--harness", "claude")
	if r.code != 2 {
		t.Errorf("no author: %+v", r)
	}
}

// --- workspace -------------------------------------------------------------

func TestInitAndDiscovery(t *testing.T) {
	ws := initWS03(t)
	cfg := readFile(t, ws, "intentions.yaml")
	for _, want := range []string{"format: intentions/0.3", "hash: sha256", "timezone: Australia/Melbourne", "default_horizon: P13W", "horizon: P4W", "subject: " + ada, "author: " + ada} {
		if !strings.Contains(cfg, want) {
			t.Errorf("config missing %q", want)
		}
	}
	for _, d := range []string{"intentions", "availability", "commitments", "resolutions"} {
		if st, err := os.Stat(filepath.Join(ws, d)); err != nil || !st.IsDir() {
			t.Errorf("missing dir %s", d)
		}
	}
	if c, err := os.ReadFile(filepath.Join(ws, "intentions.md")); err != nil {
		t.Error("missing intentions.md")
	} else if s := string(c); !strings.Contains(s, "## Activity terms") || !strings.Contains(s, "## Termini") || !strings.Contains(s, "a practice the person chooses to keep doing") || !strings.Contains(s, "What is it for?") || !strings.Contains(s, "is refused") {
		t.Errorf("intentions.md lacks the conventions:\n%s", s)
	}
	if strings.Contains(cfg, "week_start") {
		t.Error("init wrote week_start")
	}
	if r := run(t, "", "", "init", filepath.Join(t.TempDir(), "y"), "--author", ada, "--week-start", "sunday"); r.code != 2 {
		t.Errorf("--week-start still accepted: %d", r.code)
	}
	south := filepath.Join(t.TempDir(), "south")
	mustOK(t, run(t, "", "", "init", south, "--author", ada, "--hemisphere", "south"), "south init")
	if !strings.Contains(readFile(t, south, "intentions.yaml"), "hemisphere: south") {
		t.Error("hemisphere not written")
	}
	// Second init refused with exit 1.
	r := run(t, "", "", "init", ws, "--author", ada)
	if r.code != 1 {
		t.Errorf("second init: %+v", r)
	}
	// Unknown timezone.
	r = run(t, "", "", "init", filepath.Join(t.TempDir(), "x"), "--author", ada, "--timezone", "Mars/Olympus")
	if r.code != 2 {
		t.Errorf("bad tz: %+v", r)
	}
	// Organisation workspace: no default subject, add without --subject refused.
	org := filepath.Join(t.TempDir(), "org")
	mustOK(t, run(t, "", "", "init", org, "--author", ada), "org")
	if strings.Contains(readFile(t, org, "intentions.yaml"), "subject:") {
		t.Error("org config carries a subject")
	}
	r = run(t, org, "", "intention", "add", "--title", "X")
	if r.code != 2 || !strings.Contains(errMsg(r), "subject") {
		t.Errorf("org add: %+v", r)
	}
	// Unsupported hash.
	bad := readFile(t, ws, "intentions.yaml")
	_ = os.WriteFile(filepath.Join(ws, "intentions.yaml"), []byte(strings.Replace(bad, "hash: sha256", "hash: sha512", 1)), 0o644)
	r = run(t, ws, "", "intention", "list")
	if r.code != 2 || !strings.Contains(errMsg(r), "sha256") {
		t.Errorf("hash: %+v", r)
	}
	_ = os.WriteFile(filepath.Join(ws, "intentions.yaml"), []byte(bad), 0o644)
	// Pointer discovery and workspace verb.
	other := t.TempDir()
	_ = os.WriteFile(filepath.Join(other, ".intentions"), []byte(ws+"\n"), 0o644)
	cwd, _ := os.Getwd()
	_ = os.Chdir(other)
	defer func() { _ = os.Chdir(cwd) }()
	t.Setenv(EnvWorkspace(), "")
	r = run(t, "", "", "workspace")
	if r.code != 0 || r.str("found_by") != "pointer" {
		t.Errorf("pointer: %+v", r)
	}
	// Strict env var.
	t.Setenv(EnvWorkspace(), t.TempDir())
	r = run(t, "", "", "workspace")
	if r.code != 5 {
		t.Errorf("strict env: %+v", r)
	}
	// Flag wins over env.
	r = run(t, ws, "", "workspace")
	if r.code != 0 || r.str("found_by") != "flag" {
		t.Errorf("flag wins: %+v", r)
	}
}

// --- intentions ------------------------------------------------------------

func TestIntentionAddMinimalAndFull(t *testing.T) {
	ws := initWS(t)
	r := addIntention(t, ws, "--title", "Draft the Q4 budget narrative")
	o := r.obj()
	if o["subject"] != ada || o["stability"] != "tentative" || o["title"] != "Draft the Q4 budget narrative" {
		t.Errorf("minimal: %v", o)
	}
	if _, has := o["window"]; has {
		t.Error("minimal has window")
	}
	if _, has := o["duration"]; has {
		t.Error("minimal has duration")
	}
	body := readFile(t, ws, r.str("path"))
	if !strings.Contains(body, "serves: []") || !strings.Contains(body, "acknowledgements: []") || !strings.Contains(body, "version: sha256:") {
		t.Errorf("minimal file:\n%s", body)
	}
	if !strings.HasPrefix(r.str("version"), "sha256:") {
		t.Errorf("version: %s", r.str("version"))
	}

	// Full example: a terminus and a means, then the spec's intention.
	term := addIntention(t, ws, "--title", "Being someone who follows through")
	means := addIntention(t, ws, "--title", "Board pack out", "--calendar", "2026-W38")
	full := addIntention(t, ws,
		"--title", "Draft the Q4 budget narrative",
		"--description", "Two focused sessions should be enough; the numbers are already in.\n",
		"--duration", "PT90M",
		"--calendar", "2026-W37",
		"--relative", means.str("id")+":FINISHTOSTART:P0D:P3D",
		"--activity", "deep-work",
		"--location", "https://example.com/places/home",
		"--serves", means.str("id")+":in-order-to",
		"--serves", term.str("id")+":for-the-sake-of",
		"--harness", "claude", "--model", "claude-fable-5-1",
		"--timestamp", "2026-09-04T09:12:00Z")
	body = readFile(t, ws, full.str("path"))
	want := "id: " + full.str("id") + "\nversion: " + full.str("version") + `
subject: https://example.com/people/ada
title: Draft the Q4 budget narrative
description: |
  Two focused sessions should be enough; the numbers are already in.
duration: PT90M
window:
  calendar: 2026-W37
  relative:
    target: ` + means.str("id") + `
    relation: FINISHTOSTART
    gap: {min: P0D, max: P3D}
stability: tentative
activity: deep-work
location:
  - https://example.com/places/home
serves:
`
	if !strings.HasPrefix(body, want) {
		t.Errorf("full example prefix:\n%s\nwant\n%s", body, want)
	}
	for _, line := range []string{"source:\n  author: https://example.com/people/ada\n  harness: claude\n  model: claude-fable-5-1\ntimestamp: 2026-09-04T09:12:00Z\nacknowledgements: []\n"} {
		if !strings.Contains(body, line) {
			t.Errorf("full example missing:\n%s\nin\n%s", line, body)
		}
	}
	// Deixis: this-week at 2026-09-04 in Melbourne is W36; next-quarter is Q4.
	r = addIntention(t, ws, "--title", "W", "--calendar", "this-week")
	if r.obj()["window"].(map[string]any)["calendar"] != "2026-W36" {
		t.Errorf("this-week: %v", r.obj()["window"])
	}
	r = addIntention(t, ws, "--title", "Q", "--calendar", "next-quarter")
	if r.obj()["window"].(map[string]any)["calendar"] != "2026-36" {
		t.Errorf("next-quarter: %v", r.obj()["window"])
	}
	// Clock alone; ranged duration; sorted lists.
	r = addIntention(t, ws, "--title", "C", "--clock", "17:00/21:00", "--duration", "PT1H:PT30M:PT2H", "--location", "https://b/", "--location", "https://a/")
	body = readFile(t, ws, r.str("path"))
	if !strings.Contains(body, "window:\n  clock: 17:00/21:00\n") || !strings.Contains(body, "duration: {nominal: PT1H, min: PT30M, max: PT2H}") || !strings.Contains(body, "location:\n  - https://a/\n  - https://b/\n") {
		t.Errorf("clock/ranged/sorted:\n%s", body)
	}
}

func TestIntentionRefusals(t *testing.T) {
	ws := initWS(t)
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"--activity", "Deep Work"}, "kebab"},
		{[]string{"--calendar", "2026-09~"}, "qualifier"},
		{[]string{"--calendar", "2026-W38/2026-W36"}, "after"},
		{[]string{"--clock", "09:00/09:00"}, "equal"},
		{[]string{"--duration", "90m"}, "ISO 8601"},
		{[]string{"--duration", "PT3H:PT30M:PT2H"}, "longer than max"},
		{[]string{"--cadence", "FREQ=WEEKLY;BYDAY=TU;BYHOUR=9"}, "clock"},
		{[]string{"--relative", "int_A:DEPENDS-ON"}, "FINISHTOSTART"},
		{[]string{"--relative", "int_missing:FINISHTOSTART"}, "does not exist"},
		{[]string{"--serves", "int_x:PARENT"}, "role"},
		{[]string{"--preference", "soonest"}, "preference"},
		{[]string{"--auto-firm", "activity=deep-work"}, "max_duration"},
		{[]string{"--location", "home"}, "absolute URI"},
		{[]string{"--stability", "maybe"}, "stability"},
	}
	for _, c := range cases {
		args := append([]string{"intention", "add", "--title", "X"}, c.args...)
		r := run(t, ws, "", args...)
		if r.code != 2 || !strings.Contains(errMsg(r), c.want) {
			t.Errorf("%v: exit %d, message %q (want %q)", c.args, r.code, errMsg(r), c.want)
		}
	}
	// Nothing was written.
	entries, _ := os.ReadDir(filepath.Join(ws, "intentions"))
	if len(entries) != 0 {
		t.Errorf("refused writes left files: %v", entries)
	}
}

func TestServesGraphRules(t *testing.T) {
	ws := initWS(t)
	a := addIntention(t, ws, "--title", "A")
	b := addIntention(t, ws, "--title", "B", "--serves", a.str("id")+":in-order-to")
	c := addIntention(t, ws, "--title", "C")
	// Multiple ends, sorted by id.
	d := addIntention(t, ws, "--title", "D", "--serves", c.str("id")+":in-order-to", "--serves", a.str("id")+":in-order-to")
	serves := d.obj()["serves"].([]any)
	if len(serves) != 2 || serves[0].(map[string]any)["id"] != a.str("id") {
		t.Errorf("multiple ends: %v", serves)
	}
	// Cycle refused at write, naming both.
	r := run(t, ws, "", "intention", "edit", a.str("id"), "--serves", b.str("id")+":in-order-to")
	if r.code != 2 || !strings.Contains(errMsg(r), a.str("id")) || !strings.Contains(errMsg(r), b.str("id")) {
		t.Errorf("cycle: %d %s", r.code, errMsg(r))
	}
	// Terminus stays a sink.
	term := addIntention(t, ws, "--title", "T")
	addIntention(t, ws, "--title", "E", "--serves", term.str("id")+":for-the-sake-of")
	r = run(t, ws, "", "intention", "edit", term.str("id"), "--serves", c.str("id")+":in-order-to")
	if r.code != 2 || !strings.Contains(errMsg(r), "terminus") {
		t.Errorf("terminus sink: %d %s", r.code, errMsg(r))
	}
	// for-the-sake-of target with serves refused.
	r = run(t, ws, "", "intention", "add", "--title", "F", "--serves", b.str("id")+":for-the-sake-of")
	if r.code != 2 || !strings.Contains(errMsg(r), "terminus") {
		t.Errorf("terminus target: %d %s", r.code, errMsg(r))
	}
	// show resolves titles.
	r = mustOK(t, run(t, ws, "", "intention", "show", b.str("id")), "show")
	res := r.json["serves_resolved"].([]any)
	if len(res) != 1 || res[0].(map[string]any)["title"] != "A" {
		t.Errorf("serves_resolved: %v", res)
	}
}

func TestFirmAndPolicies(t *testing.T) {
	ws := initWS(t)
	a := addIntention(t, ws, "--title", "A", "--duration", "PT20M")
	// Person firms.
	r := mustOK(t, run(t, ws, "", "intention", "firm", a.str("id")), "person firm")
	if r.obj()["stability"] != "firm" || r.str("previous_version") == r.str("version") {
		t.Errorf("person firm: %v", r.json)
	}
	// Harness without policy.
	b := addIntention(t, ws, "--title", "B", "--duration", "PT20M")
	r = run(t, ws, "", "intention", "firm", b.str("id"), "--harness", "claude")
	if r.code != 2 || !strings.Contains(errMsg(r), "--policy") {
		t.Errorf("harness no policy: %d %s", r.code, errMsg(r))
	}
	if strings.Contains(readFile(t, ws, b.str("path")), "stability: firm") {
		t.Error("file changed after refusal")
	}
	// Policy written as a mapping.
	p := addIntention(t, ws, "--title", "Small things may be firmed", "--auto-firm", "max_duration=PT30M,stability=tentative")
	if !strings.Contains(readFile(t, ws, p.str("path")), "auto_firm: {max_duration: PT30M, stability: tentative}") {
		t.Errorf("policy file:\n%s", readFile(t, ws, p.str("path")))
	}
	// A tentative policy is a draft: refused by name, with the person's command.
	r = run(t, ws, "", "intention", "firm", b.str("id"), "--harness", "claude", "--policy", p.str("id"))
	if r.code != 2 || !strings.Contains(errMsg(r), "draft") || !strings.Contains(errMsg(r), "intentions intention firm "+p.str("id")) {
		t.Errorf("draft policy: %d %s", r.code, errMsg(r))
	}
	mustOK(t, run(t, ws, "", "intention", "firm", p.str("id")), "person firms the policy")
	// Harness under policy: firmed_under written after stability, version moves only for the stability edit.
	r = mustOK(t, run(t, ws, "", "intention", "firm", b.str("id"), "--harness", "claude", "--policy", p.str("id")), "harness under policy")
	if r.str("policy") != p.str("id") || r.obj()["stability"] != "firm" || r.obj()["firmed_under"] != p.str("id") {
		t.Errorf("policy result: %v", r.json)
	}
	body := readFile(t, ws, b.str("path"))
	if !strings.Contains(body, "stability: firm\nfirmed_under: "+p.str("id")+"\n") {
		t.Errorf("firmed_under placement:\n%s", body)
	}
	if !strings.HasPrefix(body, "id: "+b.str("id")+"\nversion: sha256:") {
		t.Errorf("version not second:\n%s", body)
	}
	// A person's own firming leaves firmed_under absent, clearing a previous one.
	mustOK(t, run(t, ws, "", "intention", "edit", b.str("id"), "--stability", "tentative"), "unfirm")
	if strings.Contains(readFile(t, ws, b.str("path")), "firmed_under") {
		t.Error("firmed_under survived unfirming")
	}
	r = mustOK(t, run(t, ws, "", "intention", "firm", b.str("id")), "person re-firm")
	if _, has := r.obj()["firmed_under"]; has {
		t.Error("person firming wrote firmed_under")
	}
	// A scheduled intention cannot be a policy.
	sched := addIntention(t, ws, "--title", "Scheduled", "--calendar", "2026-W37")
	d := addIntention(t, ws, "--title", "D2", "--duration", "PT10M")
	r = run(t, ws, "", "intention", "firm", d.str("id"), "--harness", "claude", "--policy", sched.str("id"))
	if r.code != 2 || !strings.Contains(errMsg(r), "terminus") {
		t.Errorf("scheduled policy: %d %s", r.code, errMsg(r))
	}
	// Conditions on termini only; a cadence needs a calendar anchor.
	if r := run(t, ws, "", "intention", "add", "--title", "X", "--calendar", "2026-W37", "--auto-select", "max_duration=PT30M"); r.code != 2 || !strings.Contains(errMsg(r), "termini") {
		t.Errorf("condition on scheduled: %d %s", r.code, errMsg(r))
	}
	if r := run(t, ws, "", "intention", "add", "--title", "X", "--cadence", "FREQ=WEEKLY;BYDAY=TU", "--calendar", "2026-09/..", "--auto-firm", "max_duration=PT30M"); r.code != 2 {
		t.Errorf("condition on recurring: %d", r.code)
	}
	if r := run(t, ws, "", "intention", "add", "--title", "X", "--cadence", "FREQ=WEEKLY;BYDAY=TU", "--clock", "09:00/12:00"); r.code != 2 || !strings.Contains(errMsg(r), "calendar anchor") {
		t.Errorf("cadence without anchor: %d %s", r.code, errMsg(r))
	}
	if r := run(t, ws, "", "availability", "add", "--subject", ada, "--duration", "PT3H", "--clock", "09:00/12:00", "--cadence", "FREQ=WEEKLY;BYDAY=TU"); r.code != 2 || !strings.Contains(errMsg(r), "calendar anchor") {
		t.Errorf("availability cadence without anchor: %d %s", r.code, errMsg(r))
	}
	// Policy not met.
	c := addIntention(t, ws, "--title", "C", "--duration", "PT2H")
	r = run(t, ws, "", "intention", "firm", c.str("id"), "--harness", "claude", "--policy", p.str("id"))
	if r.code != 2 || !strings.Contains(errMsg(r), "max_duration") {
		t.Errorf("policy not met: %d %s", r.code, errMsg(r))
	}
	// add --stability firm by a harness is refused; by a person accepted.
	r = run(t, ws, "", "intention", "add", "--title", "D", "--stability", "firm", "--harness", "claude")
	if r.code != 2 {
		t.Errorf("harness add firm: %d", r.code)
	}
	addIntention(t, ws, "--title", "D", "--stability", "firm")
	// Harness drafts tentative.
	addIntention(t, ws, "--title", "E", "--harness", "claude")
}

func TestEditAndRetire(t *testing.T) {
	ws := initWS(t)
	a := addIntention(t, ws, "--title", "A", "--calendar", "2026-09", "--activity", "deep-work", "--clock", "09:00/12:00")
	// Window narrowed keeps id and clock; version changes.
	r := mustOK(t, run(t, ws, "", "intention", "edit", a.str("id"), "--calendar", "2026-W37"), "narrow")
	w := r.obj()["window"].(map[string]any)
	if w["calendar"] != "2026-W37" || w["clock"] != "09:00/12:00" || r.str("id") != a.str("id") || r.json["projection_changed"] != true {
		t.Errorf("narrow: %v", r.json)
	}
	// Prose edit leaves version.
	r = mustOK(t, run(t, ws, "", "intention", "edit", a.str("id"), "--description", "more detail"), "prose")
	if r.json["projection_changed"] != false || r.str("previous_version") != r.str("version") {
		t.Errorf("prose edit: %v", r.json)
	}
	// Clear optional field.
	r = mustOK(t, run(t, ws, "", "intention", "edit", a.str("id"), "--clear-activity"), "clear")
	if _, has := r.obj()["activity"]; has {
		t.Error("activity not cleared")
	}
	// Subject change refused.
	r = run(t, ws, "", "intention", "edit", a.str("id"), "--title", "x", "--calendar", "2026-10")
	mustOK(t, r, "edit ok")
	// Retire: superseded without target, wrong kind, superseded-by on fulfilled.
	c := addIntention(t, ws, "--title", "C")
	for _, args := range [][]string{
		{"--kind", "superseded"},
		{"--kind", "cancelled"},
		{"--kind", "fulfilled", "--superseded-by", c.str("id")},
		{"--kind", "superseded", "--superseded-by", "int_missing"},
	} {
		full := append([]string{"intention", "retire", a.str("id")}, args...)
		if r := run(t, ws, "", full...); r.code != 2 {
			t.Errorf("%v: exit %d %s", args, r.code, errMsg(r))
		}
	}
	r = mustOK(t, run(t, ws, "", "intention", "retire", a.str("id"), "--kind", "superseded", "--superseded-by", c.str("id"), "--reason", "split", "--now", now), "retire")
	body := readFile(t, ws, a.str("path"))
	if !strings.Contains(body, "retired:\n  kind: superseded\n  reason: split\n  superseded_by: "+c.str("id")+"\n  source:\n    author: "+ada+"\n  timestamp: 2026-09-04T09:00:00Z\n") || !strings.HasPrefix(body, "id: "+a.str("id")+"\nversion: "+r.str("version")+"\n") {
		t.Errorf("retired file:\n%s", body)
	}
	if r.str("previous_version") == r.str("version") {
		t.Error("retirement kept version")
	}
	// Retired object refuses edits and a second retirement.
	if r := run(t, ws, "", "intention", "edit", a.str("id"), "--title", "z"); r.code != 2 {
		t.Errorf("edit retired: %d", r.code)
	}
	if r := run(t, ws, "", "intention", "retire", a.str("id"), "--kind", "abandoned"); r.code != 2 {
		t.Errorf("second retire: %d", r.code)
	}
	// List excludes retired by default; --retired lists it.
	r = mustOK(t, run(t, ws, "", "intention", "list"), "list")
	if int(r.json["count"].(float64)) != 1 {
		t.Errorf("list count: %v", r.json["count"])
	}
	r = mustOK(t, run(t, ws, "", "intention", "list", "--retired"), "list retired")
	if int(r.json["count"].(float64)) != 1 {
		t.Errorf("retired count: %v", r.json["count"])
	}
	// Standing filter.
	addIntention(t, ws, "--title", "S", "--cadence", "FREQ=WEEKLY;BYDAY=TU", "--calendar", "2026-09/..")
	r = mustOK(t, run(t, ws, "", "intention", "list", "--recurring"), "recurring")
	if int(r.json["count"].(float64)) != 1 {
		t.Errorf("recurring count: %v", r.json["count"])
	}
	if r := run(t, ws, "", "intention", "list", "--standing"); r.code != 2 {
		t.Errorf("--standing still accepted: %d", r.code)
	}
}

// --- availability ----------------------------------------------------------

func addAvail(t *testing.T, ws string, args ...string) result {
	t.Helper()
	full := append([]string{"availability", "add", "--now", now, "--subject", ada}, args...)
	return mustOK(t, run(t, ws, "", full...), "availability add "+strings.Join(args, " "))
}

func TestAvailabilityAddAndRules(t *testing.T) {
	ws := initWS(t)
	// Room availability.
	r := mustOK(t, run(t, ws, "", "availability", "add", "--subject", "https://example.org/rooms/3", "--calendar", "2026-W37", "--duration", "PT8H", "--now", now), "room")
	o := r.obj()
	if o["subject"] != "https://example.org/rooms/3" || o["scope"] != "personal" || o["source"].(map[string]any)["author"] != ada {
		t.Errorf("room: %v", o)
	}
	if _, has := o["conditional"]; has {
		t.Error("room has conditional")
	}
	// Recurring mornings matches the spec's example.
	r = addAvail(t, ws, "--title", "Tuesday mornings for deep work", "--duration", "PT3H", "--calendar", "2026-09/2026-12", "--clock", "09:00/12:00", "--conditional", "writing", "--conditional", "deep-work", "--location", "https://example.com/places/home", "--cadence", "FREQ=WEEKLY;BYDAY=TU", "--valid-until", "2026-12", "--timestamp", "2026-09-04T09:20:00Z")
	body := readFile(t, ws, r.str("path"))
	want := "id: " + r.str("id") + "\nversion: " + r.str("version") + `
subject: https://example.com/people/ada
title: Tuesday mornings for deep work
duration: PT3H
window:
  calendar: 2026-09/2026-12
  clock: 09:00/12:00
conditional:
  - deep-work
  - writing
location:
  - https://example.com/places/home
cadence: FREQ=WEEKLY;BYDAY=TU
valid_until: 2026-12
scope: personal
source:
  author: https://example.com/people/ada
timestamp: 2026-09-04T09:20:00Z
`
	if body != want {
		t.Errorf("example:\n%s\nwant\n%s", body, want)
	}
	if r.str("effective_valid_until") != "2027-01-01T00:00:00Z" && !strings.HasPrefix(r.str("effective_valid_until"), "2026-12-31T13:00:00Z") {
		t.Errorf("explicit horizon: %s", r.str("effective_valid_until"))
	}
	// Missing duration, missing window, malformed conditional, unknown subject accepted.
	if r := run(t, ws, "", "availability", "add", "--subject", ada, "--calendar", "2026-W37"); r.code != 2 || !strings.Contains(errMsg(r), "capacity") {
		t.Errorf("missing capacity: %d %s", r.code, errMsg(r))
	}
	if r := run(t, ws, "", "availability", "add", "--subject", ada, "--duration", "PT1H"); r.code != 2 || !strings.Contains(errMsg(r), "window") {
		t.Errorf("missing window: %d %s", r.code, errMsg(r))
	}
	if r := run(t, ws, "", "availability", "add", "--subject", ada, "--duration", "PT1H", "--calendar", "2026-W37", "--conditional", "Deep Work"); r.code != 2 {
		t.Errorf("malformed conditional: %d", r.code)
	}
	if r := run(t, ws, "", "availability", "add", "--duration", "PT1H", "--calendar", "2026-W37"); r.code != 2 || !strings.Contains(errMsg(r), "subject") {
		t.Errorf("no subject: %d %s", r.code, errMsg(r))
	}
	mustOK(t, run(t, ws, "", "availability", "add", "--subject", "https://nowhere.example/thing", "--duration", "PT1H", "--calendar", "2026-W37"), "unknown subject")
}

func TestAvailabilityHorizonRenewSupersede(t *testing.T) {
	ws := initWS(t)
	// Default horizon from timestamp plus P13W.
	r := addAvail(t, ws, "--duration", "PT3H", "--calendar", "2026-09/2026-12", "--cadence", "FREQ=WEEKLY;BYDAY=TU", "--timestamp", "2026-09-04T00:00:00Z")
	if r.str("effective_valid_until") != "2026-12-04T00:00:00Z" || r.str("effective_valid_until_from") != "default_horizon" {
		t.Errorf("default horizon: %s %s", r.str("effective_valid_until"), r.str("effective_valid_until_from"))
	}
	if strings.Contains(readFile(t, ws, r.str("path")), "valid_until") {
		t.Error("default horizon written to file")
	}
	// Backdated origin.
	b := addAvail(t, ws, "--duration", "PT3H", "--calendar", "2026-09/2026-12", "--cadence", "FREQ=WEEKLY;BYDAY=TU", "--timestamp", "2026-08-01T00:00:00Z")
	if b.str("effective_valid_until") != "2026-10-31T00:00:00Z" {
		t.Errorf("backdated: %s", b.str("effective_valid_until"))
	}
	// One-off expires with its window.
	c := addAvail(t, ws, "--duration", "PT1H", "--calendar", "2026-W37")
	if c.str("effective_valid_until_from") != "window" || !strings.HasPrefix(c.str("effective_valid_until"), "2026-09-13T14:00:00Z") {
		t.Errorf("one-off: %s %s", c.str("effective_valid_until"), c.str("effective_valid_until_from"))
	}
	// Renew keeps id, changes version; moving earlier refused.
	id := r.str("id")
	rn := mustOK(t, run(t, ws, "", "availability", "renew", id, "--valid-until", "2027-03", "--now", now), "renew")
	if rn.str("id") != id || rn.str("previous_version") == rn.str("version") || rn.obj()["valid_until"] != "2027-03" {
		t.Errorf("renew: %v", rn.json)
	}
	if r := run(t, ws, "", "availability", "renew", id, "--valid-until", "2026-01", "--now", now); r.code != 2 {
		t.Errorf("renew earlier: %d %s", r.code, errMsg(r))
	}
	// Edit: prose ok, widen ok, narrow refused, terms refused naming supersede.
	mustOK(t, run(t, ws, "", "availability", "edit", id, "--title", "renamed"), "edit prose")
	mustOK(t, run(t, ws, "", "availability", "edit", id, "--scope", "organisation"), "widen")
	if r := run(t, ws, "", "availability", "edit", id, "--scope", "personal"); r.code != 2 {
		t.Errorf("narrow: %d", r.code)
	}
	for _, args := range [][]string{{"--conditional", "writing"}, {"--clock", "13:00/16:00"}, {"--duration", "PT1H"}, {"--location", "https://x/"}} {
		full := append([]string{"availability", "edit", id}, args...)
		r := run(t, ws, "", full...)
		if r.code != 2 || !strings.Contains(errMsg(r), "supersede") {
			t.Errorf("%v: %d %s", args, r.code, errMsg(r))
		}
	}
	// Supersede.
	s := mustOK(t, run(t, ws, "", "availability", "supersede", id, "--clock", "13:00/16:00", "--now", now), "supersede")
	newID := s.str("id")
	if newID == id || s.obj()["window"].(map[string]any)["clock"] != "13:00/16:00" || s.obj()["window"].(map[string]any)["calendar"] != "2026-09/2026-12" || s.obj()["scope"] != "organisation" {
		t.Errorf("supersede new: %v", s.obj())
	}
	old := readFile(t, ws, "availability/"+id+".yaml")
	if !strings.Contains(old, "retired:\n  kind: superseded\n  superseded_by: "+newID) {
		t.Errorf("old not retired:\n%s", old)
	}
	if r := run(t, ws, "", "availability", "renew", id, "--valid-until", "2028"); r.code != 2 {
		t.Errorf("renew retired: %d", r.code)
	}
	// Retire kinds.
	if r := run(t, ws, "", "availability", "retire", newID, "--kind", "abandoned"); r.code != 2 || !strings.Contains(errMsg(r), "retracted") {
		t.Errorf("wrong kind: %d %s", r.code, errMsg(r))
	}
	rt := mustOK(t, run(t, ws, "", "availability", "retire", newID, "--kind", "retracted", "--reason", "No longer at home on Tuesdays"), "retract")
	if !strings.Contains(readFile(t, ws, rt.str("path")), "reason: No longer at home on Tuesdays") {
		t.Error("reason missing")
	}
	// List filters.
	l := mustOK(t, run(t, ws, "", "availability", "list", "--subject", ada), "list")
	if int(l.json["count"].(float64)) != 2 {
		t.Errorf("list count: %v", l.json["count"])
	}
	l = mustOK(t, run(t, ws, "", "availability", "list", "--retired"), "list retired")
	if int(l.json["count"].(float64)) != 2 {
		t.Errorf("retired count: %v", l.json["count"])
	}
	if r := run(t, ws, "", "availability", "show", id); r.code != 0 || r.str("effective_valid_until_from") != "explicit" {
		t.Errorf("show: %d %v", r.code, r.json)
	}
}

// --- show, version-of, bounds, validate, index -----------------------------

func TestShowVersionBounds(t *testing.T) {
	ws := initWS(t)
	a := addIntention(t, ws, "--title", "A", "--calendar", "2026-W37", "--clock", "09:00/12:00", "--duration", "PT1H")
	r := mustOK(t, run(t, ws, "", "show", a.str("id")), "show")
	if r.str("type") != "intention" || r.str("version") != a.str("version") {
		t.Errorf("show: %v", r.json)
	}
	tr := text(t, ws, "show", a.str("id"))
	if !strings.HasPrefix(tr.stdout, "id: "+a.str("id")+"\n") {
		t.Errorf("show text:\n%s", tr.stdout)
	}
	r = mustOK(t, run(t, ws, "", "version-of", a.str("id"), "--projection"), "version-of")
	if r.str("version") != a.str("version") || !strings.Contains(r.str("canonical"), `"calendar":"2026-W37"`) {
		t.Errorf("version-of: %v", r.json)
	}
	// Stale cache warned by validate and surfaced by show.
	path := filepath.Join(ws, a.str("path"))
	body := readFile(t, ws, a.str("path"))
	_ = os.WriteFile(path, []byte(strings.Replace(body, "calendar: 2026-W37", "calendar: 2026-W38", 1)), 0o644)
	r = mustOK(t, run(t, ws, "", "show", a.str("id")), "show stale")
	if r.str("version_cached") != a.str("version") || r.str("version") == a.str("version") {
		t.Errorf("stale: %v", r.json)
	}
	r = run(t, ws, "", "validate")
	if r.code != 0 {
		t.Errorf("validate stale: %d", r.code)
	}
	found := 0
	for _, f := range r.json["findings"].([]any) {
		if c := f.(map[string]any)["code"]; c == "stale_version" || c == "index_drift" {
			found++
		}
	}
	if found != 2 {
		t.Errorf("stale findings: %v", r.json["findings"])
	}
	// Bounds of the object and ad hoc.
	r = mustOK(t, run(t, ws, "", "bounds", a.str("id")), "bounds id")
	if int(r.json["count"].(float64)) != 7 {
		t.Errorf("bounds count: %v", r.json)
	}
	r = mustOK(t, run(t, ws, "", "bounds", "--calendar", "2026-W37", "--clock", "09:00/12:00"), "bounds ad hoc")
	ivs := r.json["intervals"].([]any)
	if len(ivs) != 7 || ivs[0].(map[string]any)["start"] != "2026-09-07T09:00:00+10:00" {
		t.Errorf("ad hoc: %v", ivs)
	}
	r = mustOK(t, run(t, ws, "", "bounds", "--calendar", "2026-W36", "--timezone", "Europe/London"), "bounds override")
	if r.json["intervals"].([]any)[0].(map[string]any)["start"] != "2026-08-31T00:00:00+01:00" {
		t.Errorf("override: %v", r.json["intervals"])
	}
	if r := run(t, ws, "", "bounds", "--calendar", "2026-W36", "--week-start", "sunday"); r.code != 2 {
		t.Errorf("--week-start still accepted: %d", r.code)
	}
	// Explicit season codes ignore the workspace hemisphere.
	r = mustOK(t, run(t, ws, "", "bounds", "--calendar", "2026-29"), "southern spring")
	if r.json["intervals"].([]any)[0].(map[string]any)["start"] != "2026-09-01T00:00:00+10:00" {
		t.Errorf("explicit southern spring: %v", r.json["intervals"])
	}
	entries, _ := os.ReadDir(filepath.Join(ws, "intentions"))
	if len(entries) != 1 {
		t.Error("bounds wrote something")
	}
}

func TestValidateAndIndexVerbs(t *testing.T) {
	ws := initWS(t)
	a := addIntention(t, ws, "--title", "A")
	r := mustOK(t, run(t, ws, "", "validate"), "clean")
	if r.json["ok"] != true {
		t.Errorf("clean: %v", r.json)
	}
	// Hand-written cycle by "merge".
	b := addIntention(t, ws, "--title", "B", "--serves", a.str("id")+":in-order-to")
	body := readFile(t, ws, a.str("path"))
	_ = os.WriteFile(filepath.Join(ws, a.str("path")), []byte(strings.Replace(body, "serves: []", "serves:\n  - {id: "+b.str("id")+", role: in-order-to}", 1)), 0o644)
	r = run(t, ws, "", "validate")
	if r.code != 4 || r.json["ok"] != false {
		t.Errorf("cycle validate: %d %v", r.code, r.json)
	}
	counts := r.json["counts"].(map[string]any)
	if counts["error"].(float64) < 2 {
		t.Errorf("counts: %v", counts)
	}
	// Unrelated add still works in a workspace with a cycle? Cycle refusal is
	// only for the edge being added; C serving A is fine.
	addIntention(t, ws, "--title", "C", "--serves", a.str("id")+":in-order-to")
	// index --check drifts after the hand edit; index rebuilds.
	r = run(t, ws, "", "index", "--check")
	if r.code != 4 || len(r.json["changed"].([]any)) != 1 {
		t.Errorf("index check: %d %v", r.code, r.json)
	}
	mustOK(t, run(t, ws, "", "index"), "index")
	mustOK(t, run(t, ws, "", "index", "--check"), "index check after rebuild")
	// Conflict markers: check fails, rebuild recovers.
	_ = os.WriteFile(filepath.Join(ws, "index.yaml"), []byte("<<<<<<< HEAD\nformat: x\n=======\n>>>>>>> b\n"), 0o644)
	if r := run(t, ws, "", "index", "--check"); r.code != 4 {
		t.Errorf("conflict check: %d", r.code)
	}
	mustOK(t, run(t, ws, "", "index"), "index after conflict")
	// Reordered file is not a finding; foreign id accepted.
	_ = os.WriteFile(filepath.Join(ws, "intentions", "int_01j9xk2p3q4r5s6t.yaml"), []byte("acknowledgements: []\ntimestamp: 2026-09-04T00:00:00Z\nsource: {author: a}\nserves: []\nstability: tentative\ntitle: foreign\nsubject: https://s/\nid: int_01j9xk2p3q4r5s6t\n"), 0o644)
	r = mustOK(t, run(t, ws, "", "show", "int_01j9xk2p3q4r5s6t"), "foreign show")
	if r.obj()["title"] != "foreign" {
		t.Errorf("foreign: %v", r.obj())
	}
	r = run(t, ws, "", "validate")
	for _, f := range r.json["findings"].([]any) {
		if f.(map[string]any)["id"] == "int_01j9xk2p3q4r5s6t" && f.(map[string]any)["severity"] == "error" {
			t.Errorf("foreign reordered file reported: %v", f)
		}
	}
	// Text mode validate lists findings.
	tr := text(t, ws, "validate")
	if tr.code != 4 || !strings.Contains(tr.stdout, "cycle") {
		t.Errorf("text validate: %d\n%s", tr.code, tr.stdout)
	}
}

// TestLegacyWorkspace reads a v0.1.0-shaped workspace: version last, an
// explicit transparent: false, week_start in the configuration. It must load,
// validate with only the expected findings, and be re-emitted canonically on
// edit.
func TestLegacyWorkspace(t *testing.T) {
	ws := initWS(t)
	cfg := readFile(t, ws, "intentions.yaml")
	_ = os.WriteFile(filepath.Join(ws, "intentions.yaml"), []byte(strings.Replace(cfg, "resolver:\n", "resolver:\n  week_start: monday\n", 1)), 0o644)
	legacy := `id: int_01a06d10-4c2e-7a91-b3f0-2d8e1a7c5b44
subject: https://example.com/people/ada
title: Legacy
window:
  calendar: 2026-W37
stability: tentative
serves: []
source:
  author: https://example.com/people/ada
timestamp: 2026-09-04T09:12:00Z
acknowledgements: []
version: sha256:0000000000000000000000000000000000000000000000000000000000000000
`
	_ = os.WriteFile(filepath.Join(ws, "intentions", "int_01a06d10-4c2e-7a91-b3f0-2d8e1a7c5b44.yaml"), []byte(legacy), 0o644)
	cmt := `id: cmt_01a06d15-3f8a-7d61-8c2b-9a4e6f1d3b05
parties:
  - uri: https://example.com/people/ada
    status: accepted
placement:
  start: 2026-09-15T10:00:00+10:00
  duration: PT1H
origin: import
transparent: false
source:
  author: https://example.com/people/ada
timestamp: 2026-09-08T14:02:00Z
acknowledgements: []
`
	_ = os.WriteFile(filepath.Join(ws, "commitments", "cmt_01a06d15-3f8a-7d61-8c2b-9a4e6f1d3b05.yaml"), []byte(cmt), 0o644)
	mustOK(t, run(t, ws, "", "index"), "index")
	r := mustOK(t, run(t, ws, "", "validate"), "legacy validates")
	got := map[string]int{}
	for _, f := range r.json["findings"].([]any) {
		got[f.(map[string]any)["code"].(string)]++
	}
	if got["stale_version"] != 1 || got["missing_version"] != 1 || got["resolver_unknown_key"] != 1 || r.json["ok"] != true {
		t.Errorf("legacy findings: %v", got)
	}
	// Bounds still work with the stale key present, and weeks are ISO.
	b := mustOK(t, run(t, ws, "", "bounds", "int_01a06d10-4c2e-7a91-b3f0-2d8e1a7c5b44"), "bounds")
	if b.json["intervals"].([]any)[0].(map[string]any)["start"] != "2026-09-07T00:00:00+10:00" {
		t.Errorf("legacy bounds: %v", b.json["intervals"])
	}
	// An edit re-emits canonically: version second, correct.
	e := mustOK(t, run(t, ws, "", "intention", "edit", "int_01a06d10-4c2e-7a91-b3f0-2d8e1a7c5b44", "--description", "touched"), "edit legacy")
	body := readFile(t, ws, e.str("path"))
	if !strings.HasPrefix(body, "id: int_01a06d10-4c2e-7a91-b3f0-2d8e1a7c5b44\nversion: "+e.str("version")+"\nsubject:") {
		t.Errorf("legacy re-emit:\n%s", body)
	}
	if strings.Count(body, "version:") != 1 {
		t.Errorf("version written twice:\n%s", body)
	}
	// The commitment shown by the generic verb re-emits without transparent.
	s := mustOK(t, run(t, ws, "", "show", "cmt_01a06d15-3f8a-7d61-8c2b-9a4e6f1d3b05"), "show legacy commitment")
	if _, has := s.obj()["transparent"]; has {
		t.Error("transparent: false re-emitted")
	}
}

// --- skill ---------------------------------------------------------------

func TestSkillShowAndInstall(t *testing.T) {
	work := t.TempDir()
	cwd, _ := os.Getwd()
	_ = os.Chdir(work)
	defer func() { _ = os.Chdir(cwd) }()
	t.Setenv("HOME", filepath.Join(work, "home"))
	t.Setenv("USERPROFILE", filepath.Join(work, "home")) // os.UserHomeDir on Windows

	// show needs no workspace and renders the embedded skill.
	show := text(t, "", "skill", "show")
	if show.code != 0 || !strings.HasPrefix(show.stdout, "---\n") || !strings.Contains(show.stdout, "name: intentions") {
		t.Fatalf("show: %d %q", show.code, show.stdout[:60])
	}
	sj := mustOK(t, run(t, "", "", "skill", "show"), "show json")
	if sj.str("content") != show.stdout || sj.str("version") != "dev" {
		t.Errorf("show json: %v", sj.json["version"])
	}
	// Fresh install writes the whole set; idempotent reinstall; check.
	r := mustOK(t, run(t, "", "", "skill", "install"), "install")
	target := filepath.Join(work, ".claude", "skills", "intentions", "SKILL.md")
	ts, _ := r.json["targets"].([]any)
	if len(ts) != 2 || r.json["path"] != nil {
		t.Fatalf("install should write two targets and flatten none: %v", r.json)
	}
	for i, name := range []string{"intentions", "intentions-calendar"} {
		tg := ts[i].(map[string]any)
		want := filepath.Join(work, ".claude", "skills", name, "SKILL.md")
		if tg["created"] != true || tg["skill"] != name || !samePath(tg["path"].(string), want) {
			t.Errorf("target %d: %v", i, tg)
		}
		if b, _ := os.ReadFile(want); string(b) != text(t, "", "skill", "show", "--skill", name).stdout {
			t.Errorf("%s: installed content differs from show --skill", name)
		}
	}
	if b, _ := os.ReadFile(target); string(b) != show.stdout {
		t.Error("installed content differs from show")
	}
	r = run(t, "", "", "skill", "install")
	for _, tg := range r.json["targets"].([]any) {
		if r.code != 0 || tg.(map[string]any)["unchanged"] != true {
			t.Errorf("reinstall: %v", r.json)
		}
	}
	r = run(t, "", "", "skill", "install", "--check")
	for _, tg := range r.json["targets"].([]any) {
		if r.code != 0 || tg.(map[string]any)["status"] != "ok" {
			t.Errorf("check: %d %v", r.code, r.json)
		}
	}
	// A foreign file is protected; --force replaces it; a drifted own file is updated.
	_ = os.WriteFile(target, []byte("# mine\n"), 0o644)
	if r := run(t, "", "", "skill", "install", "--skill", "intentions"); r.code != 1 || !strings.Contains(errMsg(r), "--force") {
		t.Errorf("foreign: %d %s", r.code, errMsg(r))
	}
	if r := run(t, "", "", "skill", "install", "--skill", "intentions", "--check"); r.code != 4 || r.str("status") != "foreign" {
		t.Errorf("check foreign: %d %v", r.code, r.json)
	}
	if r := run(t, "", "", "skill", "install", "--skill", "intentions", "--force"); r.code != 0 || r.json["updated"] != true {
		t.Errorf("force: %v", r.json)
	}
	b, _ := os.ReadFile(target)
	_ = os.WriteFile(target, []byte(strings.Replace(string(b), "## The loop", "## The loop!", 1)), 0o644)
	if r := run(t, "", "", "skill", "install", "--skill", "intentions", "--check"); r.code != 4 || r.str("status") != "differs" {
		t.Errorf("check differs: %d %v", r.code, r.json)
	}
	if r := run(t, "", "", "skill", "install", "--skill", "intentions"); r.code != 0 || r.json["updated"] != true {
		t.Errorf("update own: %v", r.json)
	}
	// Presets: copilot, agents (user), cursor, agents-md, several at once, --dir.
	mustOK(t, run(t, "", "", "skill", "install", "--harness", "copilot"), "copilot")
	if _, err := os.Stat(filepath.Join(work, ".github", "skills", "intentions", "SKILL.md")); err != nil {
		t.Error("copilot target missing")
	}
	mustOK(t, run(t, "", "", "skill", "install", "--harness", "agents", "--user"), "agents user")
	if _, err := os.Stat(filepath.Join(work, "home", ".agents", "skills", "intentions", "SKILL.md")); err != nil {
		t.Error("agents user target missing")
	}
	mustOK(t, run(t, "", "", "skill", "install", "--harness", "cursor"), "cursor")
	if c, _ := os.ReadFile(filepath.Join(work, ".cursor", "rules", "intentions.mdc")); !strings.Contains(string(c), "alwaysApply: false") {
		t.Error("cursor rule shape")
	}
	_ = os.WriteFile(filepath.Join(work, "AGENTS.md"), []byte("# Project\n\nBuild with make.\n"), 0o644)
	mustOK(t, run(t, "", "", "skill", "install", "--harness", "agents-md"), "agents-md")
	am, _ := os.ReadFile(filepath.Join(work, "AGENTS.md"))
	if !strings.HasPrefix(string(am), "# Project\n\nBuild with make.\n\n<!-- intentions:skill:start") || !strings.HasSuffix(string(am), "<!-- intentions:skill:end -->\n") {
		t.Errorf("agents-md splice:\n%s", am[:200])
	}
	multi := mustOK(t, run(t, "", "", "skill", "install", "--harness", "claude", "--harness", "cursor"), "multi")
	if len(multi.json["targets"].([]any)) != 4 {
		t.Errorf("multi targets: %v", multi.json["targets"])
	}
	mustOK(t, run(t, "", "", "skill", "install", "--dir", filepath.Join(work, "tmp", "skills")), "dir")
	if _, err := os.Stat(filepath.Join(work, "tmp", "skills", "SKILL.md")); err != nil {
		t.Error("dir target missing")
	}
	// Conflicting flags.
	for _, args := range [][]string{
		{"--user", "--dir", "x"},
		{"--harness", "cursor", "--user"},
		{"--file", "AGENTS.md"},
		{"--harness", "nope"},
		{"--skill", "nope"},
		{"--harness", "agents-md", "--skill", "intentions"},
		{"--dir", "x", "--skill", "intentions", "--skill", "intentions-calendar"},
	} {
		full := append([]string{"skill", "install"}, args...)
		if r := run(t, "", "", full...); r.code != 2 {
			t.Errorf("%v: exit %d", args, r.code)
		}
	}
	// Copilot duplicate warning: three project locations now hold a skill.
	w := mustOK(t, run(t, "", "", "skill", "install", "--harness", "agents"), "agents project")
	if ws, _ := w.json["warnings"].([]any); len(ws) == 0 {
		t.Error("expected a duplicate-location warning")
	}
}

// --- resolution loop ---------------------------------------------------------

const rnow = "2026-09-10T00:00:00Z"

func TestResolutionLoop(t *testing.T) {
	ws := initWS(t)
	av := func(args ...string) result {
		full := append([]string{"availability", "add", "--now", rnow, "--subject", ada}, args...)
		return mustOK(t, run(t, ws, "", full...), "availability add")
	}
	add := func(args ...string) result {
		full := append([]string{"intention", "add", "--now", rnow}, args...)
		return mustOK(t, run(t, ws, "", full...), "intention add")
	}
	av("--title", "Tuesday mornings", "--duration", "PT3H", "--calendar", "2026-09/2026-12", "--clock", "09:00/12:00", "--conditional", "deep-work", "--cadence", "FREQ=WEEKLY;BYDAY=TU")
	av("--title", "Weekday afternoons", "--duration", "PT4H", "--calendar", "2026-09/2026-12", "--clock", "13:00/17:00", "--conditional", "meeting", "--cadence", "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR")
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", "https://example.com/rooms/3", "--duration", "PT8H", "--calendar", "2026-09/2026-12", "--clock", "08:00/18:00", "--cadence", "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"), "room")

	// Resolve: rank-1 candidates inside Tuesday morning, 15-minute grid, limit keeps the count.
	a := add("--title", "Draft the budget narrative", "--duration", "PT90M", "--calendar", "2026-W38", "--activity", "deep-work")
	r := mustOK(t, run(t, ws, "", "resolve", a.str("id"), "--limit", "4", "--now", rnow), "resolve")
	cands := r.json["candidates"].([]any)
	if len(cands) != 4 || int(r.json["candidates_considered"].(float64)) != 7 || cands[0].(map[string]any)["start"] != "2026-09-15T09:00:00+10:00" || cands[0].(map[string]any)["rank"].(float64) != 1 {
		t.Fatalf("resolve: %v", r.json)
	}
	if fi, _ := os.ReadDir(filepath.Join(ws, "resolutions")); len(fi) != 0 {
		t.Error("resolve wrote a record")
	}
	// Refusals: no duration; placed without --replace later.
	noDur := add("--title", "No duration", "--calendar", "2026-W38")
	if r := run(t, ws, "", "resolve", noDur.str("id"), "--now", rnow); r.code != 2 || !strings.Contains(errMsg(r), "duration") {
		t.Errorf("no duration: %d %s", r.code, errMsg(r))
	}
	// Select by a person.
	s := mustOK(t, run(t, ws, "", "select", a.str("id"), "--candidate", "1", "--now", rnow), "select")
	rec := s.json["resolution"].(map[string]any)
	if rec["selector"] != "person" || rec["intention"] != a.str("id") || rec["candidates_considered"].(float64) != 7 || len(rec["supply"].([]any)) != 1 {
		t.Errorf("record: %v", rec)
	}
	// The written placement carries the resolver's zone; the candidate stays an instant.
	if s.json["intention"].(map[string]any)["placement"].(map[string]any)["start"] != "2026-09-15T09:00:00+10:00[Australia/Melbourne]" || rec["placement"].(map[string]any)["start"] != "2026-09-15T09:00:00+10:00[Australia/Melbourne]" || s.json["candidate"].(map[string]any)["start"] != "2026-09-15T09:00:00+10:00" {
		t.Errorf("placement: %v", s.json)
	}
	if body := readFile(t, ws, "intentions/"+a.str("id")+".yaml"); !strings.Contains(body, "\n  start: 2026-09-15T09:00:00+10:00[Australia/Melbourne]\n") {
		t.Errorf("zoned start not written plain:\n%s", body)
	}
	body := readFile(t, ws, "resolutions/"+rec["id"].(string)+".yaml")
	if !strings.HasPrefix(body, "id: res_") || !strings.Contains(body, "\ntimestamp: 2026-09-10T00:00:00Z\nsupply:\n  - avl_") {
		t.Errorf("record file:\n%s", body)
	}
	if r := run(t, ws, "", "select", a.str("id"), "--candidate", "2", "--now", rnow); r.code != 2 || !strings.Contains(errMsg(r), "--replace") {
		t.Errorf("placed without replace: %d %s", r.code, errMsg(r))
	}
	// Capacity: the 3h morning holds 90m + 1h; a second 90m no longer fits there.
	b := add("--title", "Read the board pack", "--duration", "PT1H", "--calendar", "2026-W38", "--activity", "deep-work")
	sb := mustOK(t, run(t, ws, "", "select", b.str("id"), "--candidate", "1", "--now", rnow), "select b")
	if sb.json["candidate"].(map[string]any)["rank"].(float64) != 1 || sb.json["candidate"].(map[string]any)["start"] != "2026-09-15T10:30:00+10:00" {
		t.Errorf("capacity-aware placement: %v", sb.json["candidate"])
	}
	c := add("--title", "One more", "--duration", "PT90M", "--calendar", "2026-09-15", "--activity", "deep-work")
	rc := mustOK(t, run(t, ws, "", "resolve", c.str("id"), "--now", rnow), "resolve c")
	if len(rc.json["candidates"].([]any)) != 0 || !strings.Contains(rc.str("reason"), "capacity") {
		t.Errorf("capacity exhausted: %v", rc.json)
	}
	// Parties create a commitment with everyone tentative.
	m := add("--title", "Review in room 3", "--duration", "PT1H", "--calendar", "2026-W38", "--activity", "meeting", "--party", "https://example.com/rooms/3")
	sm := mustOK(t, run(t, ws, "", "select", m.str("id"), "--candidate", "1", "--now", rnow), "select meeting")
	cmt := sm.json["commitment"].(map[string]any)
	parties := cmt["parties"].([]any)
	if len(parties) != 2 || parties[0].(map[string]any)["status"] != "tentative" || cmt["origin"].(map[string]any)["resolution"] != sm.json["resolution"].(map[string]any)["id"] || cmt["intention"] != m.str("id") {
		t.Errorf("commitment: %v", cmt)
	}
	if len(sm.json["flags"].([]any)) != 0 {
		t.Errorf("fresh selection flagged: %v", sm.json["flags"])
	}
	// Displacement: a 2h intention in a 2h window over the tentative commitment.
	cmtStart := cmt["placement"].(map[string]any)["start"].(string) // 2026-09-14T13:00:00+10:00
	day, hour := cmtStart[:10], cmtStart[11:16]
	d := add("--title", "Displacer", "--duration", "PT2H", "--calendar", day, "--clock", hour+"/15:00", "--activity", "meeting")
	rd := mustOK(t, run(t, ws, "", "resolve", d.str("id"), "--now", rnow), "resolve displacer")
	top := rd.json["candidates"].([]any)[0].(map[string]any)
	if top["rank"].(float64) != 2 || top["displaces"].([]any)[0] != cmt["id"] {
		t.Errorf("displacing candidate: %v", top)
	}
	sd := mustOK(t, run(t, ws, "", "select", d.str("id"), "--candidate", "1", "--now", rnow), "select displacer")
	if sd.json["resolution"].(map[string]any)["displaced"].([]any)[0] != cmt["id"] || len(sd.json["flags"].([]any)) != 2 {
		t.Errorf("displacement recorded and flagged: %v %v", sd.json["resolution"], sd.json["flags"])
	}
	after := mustOK(t, run(t, ws, "", "show", cmt["id"].(string)), "show displaced")
	if after.obj()["placement"].(map[string]any)["start"] != cmtStart || after.obj()["parties"].([]any)[0].(map[string]any)["status"] != "tentative" {
		t.Error("displaced commitment was changed")
	}
	// Check on demand, scoped and with --fail-on-flags.
	ck := mustOK(t, run(t, ws, "", "check", "--now", rnow), "check")
	if int(ck.json["count"].(float64)) != 2 {
		t.Errorf("check count: %v", ck.json)
	}
	if r := run(t, ws, "", "check", d.str("id"), "--fail-on-flags", "--now", rnow); r.code != 4 || int(r.json["count"].(float64)) != 2 {
		t.Errorf("scoped check: %d %v", r.code, r.json)
	}
	// Acknowledge on the displacer suppresses its flag; the counterpart keeps its own.
	if r := run(t, ws, "", "acknowledge", d.str("id"), "--kind", "overlap"); r.code != 2 {
		t.Errorf("unknown kind: %d", r.code)
	}
	if r := run(t, ws, "", "acknowledge", d.str("id"), "--kind", "window-clash", "--now", rnow); r.code != 2 || !strings.Contains(errMsg(r), "counterpart") {
		t.Errorf("missing counterpart: %d %s", r.code, errMsg(r))
	}
	dv := mustOK(t, run(t, ws, "", "version-of", d.str("id")), "version-of d")
	ack := mustOK(t, run(t, ws, "", "acknowledge", d.str("id"), "--kind", "window-clash", "--counterpart", cmt["id"].(string), "--reason", "The review can move", "--now", rnow), "acknowledge")
	entry := ack.json["acknowledgement"].(map[string]any)
	cv := mustOK(t, run(t, ws, "", "version-of", cmt["id"].(string)), "version-of")
	if entry["counterpart_version"] != cv.str("version") || ack.str("version") != dv.str("version") || len(ack.json["flags"].([]any)) != 0 {
		t.Errorf("acknowledgement: %v flags %v", entry, ack.json["flags"])
	}
	ck = mustOK(t, run(t, ws, "", "check", "--now", rnow), "check after ack")
	if int(ck.json["count"].(float64)) != 1 || ck.json["flags"].([]any)[0].(map[string]any)["subject"] != cmt["id"] {
		t.Errorf("suppression: %v", ck.json)
	}
	// A prose edit on the counterpart's intention keeps the suppression; show carries flags.
	mustOK(t, run(t, ws, "", "intention", "edit", m.str("id"), "--description", "prose", "--now", rnow), "prose edit")
	if r := mustOK(t, run(t, ws, "", "intention", "show", d.str("id"), "--now", rnow), "show"); len(r.json["flags"].([]any)) != 0 {
		t.Errorf("prose edit lapsed: %v", r.json["flags"])
	}
	// Replace: a new record, the old placement reported.
	rep := mustOK(t, run(t, ws, "", "select", a.str("id"), "--candidate", "2", "--replace", "--now", rnow), "replace")
	if rep.json["replaced"].(map[string]any)["start"] != "2026-09-15T09:00:00+10:00[Australia/Melbourne]" {
		t.Errorf("replace: %v", rep.json["replaced"])
	}
	if fi, _ := os.ReadDir(filepath.Join(ws, "resolutions")); len(fi) != 5 {
		t.Errorf("records: %d", len(fi))
	}
	// Policy selection by a harness; refused for a person and for a non-covering policy.
	p := add("--title", "Small things", "--auto-select", "max_duration=PT30M")
	q := add("--title", "Quick", "--duration", "PT15M", "--calendar", "2026-W39", "--activity", "meeting")
	if r := run(t, ws, "", "select", q.str("id"), "--policy", p.str("id"), "--now", rnow); r.code != 2 {
		t.Errorf("person with policy: %d", r.code)
	}
	if r := run(t, ws, "", "select", q.str("id"), "--policy", p.str("id"), "--harness", "claude", "--now", rnow); r.code != 2 || !strings.Contains(errMsg(r), "draft") {
		t.Errorf("draft policy select: %d %s", r.code, errMsg(r))
	}
	mustOK(t, run(t, ws, "", "intention", "firm", p.str("id")), "person firms the policy")
	sq := mustOK(t, run(t, ws, "", "select", q.str("id"), "--policy", p.str("id"), "--harness", "claude", "--now", rnow), "policy select")
	if sq.json["resolution"].(map[string]any)["selector"] != p.str("id") || sq.json["resolution"].(map[string]any)["source"].(map[string]any)["harness"] != "claude" {
		t.Errorf("policy record: %v", sq.json["resolution"])
	}
	long := add("--title", "Long", "--duration", "PT2H", "--calendar", "2026-W39", "--activity", "meeting")
	if r := run(t, ws, "", "select", long.str("id"), "--policy", p.str("id"), "--harness", "claude", "--now", rnow); r.code != 2 || !strings.Contains(errMsg(r), "max_duration") {
		t.Errorf("policy not covering: %d %s", r.code, errMsg(r))
	}
	// Generate: instances, idempotent, resolve generates first.
	rec2 := add("--title", "Weekly 1:1", "--duration", "PT30M", "--calendar", "2026-09/2026-12", "--clock", "14:00/15:00", "--cadence", "FREQ=WEEKLY;BYDAY=TU")
	g := mustOK(t, run(t, ws, "", "generate", "--horizon", "P2W", "--now", rnow), "generate")
	if int(g.json["count"].(float64)) != 2 || g.json["created"].([]any)[0].(map[string]any)["occurrence"] != "2026-09-15" {
		t.Errorf("generate: %v", g.json)
	}
	g2 := mustOK(t, run(t, ws, "", "generate", "--horizon", "P2W", "--now", rnow), "generate again")
	if int(g2.json["count"].(float64)) != 0 || len(g2.json["skipped"].([]any)) != 2 {
		t.Errorf("idempotent: %v", g2.json)
	}
	li := mustOK(t, run(t, ws, "", "intention", "list", "--instances-of", rec2.str("id")), "instances")
	if int(li.json["count"].(float64)) != 2 {
		t.Errorf("instances: %v", li.json["count"])
	}
	later := add("--title", "Later", "--duration", "PT1H", "--calendar", "2026-W40", "--activity", "deep-work")
	rl := mustOK(t, run(t, ws, "", "resolve", later.str("id"), "--now", rnow), "resolve generates")
	if len(rl.json["generated"].([]any)) != 1 {
		t.Errorf("resolve generated: %v", rl.json["generated"])
	}
	// Placed and unplaced filters; validate stays clean; index matches.
	pl := mustOK(t, run(t, ws, "", "intention", "list", "--placed"), "placed")
	up := mustOK(t, run(t, ws, "", "intention", "list", "--unplaced"), "unplaced")
	if int(pl.json["count"].(float64)) != 5 || int(up.json["count"].(float64)) < 5 {
		t.Errorf("placed %v unplaced %v", pl.json["count"], up.json["count"])
	}
	mustOK(t, run(t, ws, "", "validate"), "validate")
	mustOK(t, run(t, ws, "", "index", "--check"), "index check")
}

func TestValidationForResolution(t *testing.T) {
	ws := initWS(t)
	rec := addIntention(t, ws, "--title", "Weekly", "--duration", "PT30M", "--calendar", "2026-09/2026-09-20", "--cadence", "FREQ=WEEKLY;BYDAY=TU")
	// An instance outside the recurring window, a placement outside its window, a selector that is not a policy.
	_ = os.WriteFile(filepath.Join(ws, "intentions", "int_inst.yaml"), []byte("id: int_inst\nsubject: "+ada+"\ntitle: t\nstability: tentative\nserves:\n  - {id: "+rec.str("id")+", role: instance-of}\noccurrence: 2027-03-02\nwindow: {calendar: 2027-03-02}\nsource: {author: a}\ntimestamp: 2026-09-04T00:00:00Z\nacknowledgements: []\n"), 0o644)
	_ = os.WriteFile(filepath.Join(ws, "intentions", "int_out.yaml"), []byte("id: int_out\nsubject: "+ada+"\ntitle: t\nstability: tentative\nserves: []\nwindow: {calendar: 2026-W37}\nplacement: {start: 2026-09-21T10:00:00+10:00, duration: PT1H}\nsource: {author: a}\ntimestamp: 2026-09-04T00:00:00Z\nacknowledgements: []\n"), 0o644)
	_ = os.WriteFile(filepath.Join(ws, "resolutions", "res_bad.yaml"), []byte("id: res_bad\nintention: int_out\nplacement: {start: 2026-09-21T10:00:00+10:00, duration: PT1H}\nselector: "+rec.str("id")+"\nsource: {author: a}\ntimestamp: 2026-09-04T00:00:00Z\n"), 0o644)
	r := run(t, ws, "", "validate")
	got := map[string]bool{}
	for _, f := range r.json["findings"].([]any) {
		got[f.(map[string]any)["code"].(string)] = true
	}
	for _, code := range []string{"occurrence_outside_window", "placement_outside_window", "selector_not_policy"} {
		if !got[code] {
			t.Errorf("missing %s: %v", code, got)
		}
	}
}

func TestUnresolved(t *testing.T) {
	ws := initWS(t)
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", ada, "--duration", "PT3H", "--calendar", "2026-09/2026-12", "--clock", "09:00/12:00", "--conditional", "deep-work", "--cadence", "FREQ=WEEKLY;BYDAY=TU"), "availability")
	add := func(args ...string) result {
		full := append([]string{"intention", "add", "--now", rnow}, args...)
		return mustOK(t, run(t, ws, "", full...), "intention add")
	}
	a := add("--title", "Ready", "--duration", "PT90M", "--calendar", "2026-W38", "--activity", "deep-work")
	b := add("--title", "Blocked", "--duration", "PT1H", "--relative", a.str("id")+":FINISHTOSTART", "--activity", "deep-work")
	c := add("--title", "Incomplete", "--calendar", "2026-W38")
	past := add("--title", "Passed", "--duration", "PT1H", "--calendar", "2026-W30", "--activity", "deep-work")
	add("--title", "Terminus")
	retired := add("--title", "Retired", "--duration", "PT1H", "--calendar", "2026-W38")
	mustOK(t, run(t, ws, "", "intention", "retire", retired.str("id"), "--kind", "abandoned", "--now", rnow), "retire")
	rec := add("--title", "Weekly", "--duration", "PT1H", "--calendar", "2026-09/2026-12", "--cadence", "FREQ=WEEKLY;BYDAY=TU", "--activity", "deep-work")
	mustOK(t, run(t, ws, "", "generate", "--horizon", "P2W", "--now", rnow), "generate")
	other := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "Someone else", "--subject", "https://example.com/people/bob", "--duration", "PT1H", "--calendar", "2026-W38"), "other")

	r := mustOK(t, run(t, ws, "", "unresolved", "--now", rnow), "unresolved")
	entries := r.json["entries"].([]any)
	status := map[string]map[string]any{}
	for _, e := range entries {
		m := e.(map[string]any)
		status[m["id"].(string)] = m
	}
	if len(entries) != 7 || int(r.json["count"].(float64)) != 7 {
		t.Fatalf("entries: %d %v", len(entries), r.json["counts"])
	}
	if e := status[a.str("id")]; e["status"] != "ready" || e["candidates"].(float64) != 7 || e["best_rank"].(float64) != 1 || e["deadline"] == nil {
		t.Errorf("ready: %v", e)
	}
	if e := status[b.str("id")]; e["status"] != "blocked" || e["blocked_on"] != a.str("id") {
		t.Errorf("blocked: %v", e)
	}
	if e := status[c.str("id")]; e["status"] != "incomplete" || !strings.Contains(e["reason"].(string), "duration") {
		t.Errorf("incomplete: %v", e)
	}
	if e := status[past.str("id")]; e["status"] != "no_candidates" || !strings.Contains(e["reason"].(string), "before now") {
		t.Errorf("passed: %v", e)
	}
	if e := status[other.str("id")]; e["status"] != "no_candidates" || !strings.Contains(e["reason"].(string), "no eligible supply") {
		t.Errorf("no supply: %v", e)
	}
	if _, ok := status[rec.str("id")]; ok || status[retired.str("id")] != nil {
		t.Error("recurring parent or retired listed")
	}
	instances := 0
	for id := range status {
		if status[id]["title"] == "Weekly" {
			instances++
		}
	}
	if instances != 2 {
		t.Errorf("instances listed: %d", instances)
	}
	// Order: the Tuesday instances (deadlines on their days) before W38's end; incomplete or passed last.
	first, last := entries[0].(map[string]any), entries[len(entries)-1].(map[string]any)
	if first["title"] != "Weekly" || last["status"] != "incomplete" && last["status"] != "no_candidates" {
		t.Errorf("order: first %v last %v", first["title"], last["status"])
	}
	counts := r.json["counts"].(map[string]any)
	if counts["ready"].(float64) != 3 || counts["blocked"].(float64) != 1 || counts["incomplete"].(float64) != 1 || counts["no_candidates"].(float64) != 2 {
		t.Errorf("counts: %v", counts)
	}
	// Subject filter, and a placed intention drops out.
	if r := mustOK(t, run(t, ws, "", "unresolved", "--subject", "https://example.com/people/bob", "--now", rnow), "subject"); int(r.json["count"].(float64)) != 1 {
		t.Errorf("subject filter: %v", r.json)
	}
	mustOK(t, run(t, ws, "", "select", a.str("id"), "--candidate", "1", "--now", rnow), "select")
	r = mustOK(t, run(t, ws, "", "unresolved", "--now", rnow), "after select")
	if int(r.json["count"].(float64)) != 6 || r.json["counts"].(map[string]any)["blocked"] != nil {
		t.Errorf("after placing A: %v", r.json["counts"])
	}
	tx := text(t, ws, "unresolved", "--now", rnow)
	if !strings.Contains(tx.stdout, "6 unresolved") || !strings.Contains(tx.stdout, "  incomplete\n  no duration") {
		t.Errorf("text:\n%s", tx.stdout)
	}
	if fi, _ := os.ReadDir(filepath.Join(ws, "resolutions")); len(fi) != 1 {
		t.Error("unresolved wrote a record")
	}
}

func TestWorkspacePointer(t *testing.T) {
	root := t.TempDir()
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	root = real
	wsDir := filepath.Join(root, "planning")
	mustOK(t, run(t, "", "", "init", wsDir, "--author", ada, "--subject", ada, "--timezone", "Australia/Melbourne"), "init")

	// Relative pointer at the repository root, and discovery through it.
	r := mustOK(t, run(t, "", "", "workspace", "pointer", wsDir, "--at", root), "pointer")
	if r.str("target") != "planning" || r.json["relative"] != true || r.str("root") != wsDir {
		t.Fatalf("pointer: %v", r.json)
	}
	body := readFileAt(t, filepath.Join(root, ".intentions"))
	if strings.TrimSpace(body) != "planning" {
		t.Errorf("pointer file: %q", body)
	}
	sub := filepath.Join(root, "src", "pkg")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	w := mustOK(t, runIn(t, sub, "workspace"), "discover through pointer")
	if w.str("found_by") != "pointer" || w.str("root") != wsDir {
		t.Errorf("discovery: %v", w.json)
	}

	// Idempotent; a different target is refused until --force.
	mustOK(t, run(t, "", "", "workspace", "pointer", wsDir, "--at", root), "rewrite same")
	other := filepath.Join(root, "other")
	mustOK(t, run(t, "", "", "init", other, "--author", ada, "--timezone", "UTC"), "init other")
	if r := run(t, "", "", "workspace", "pointer", other, "--at", root); r.code != 1 || !strings.Contains(errMsg(r), "--force") {
		t.Errorf("clobber refused: %d %s", r.code, errMsg(r))
	}
	if strings.TrimSpace(readFileAt(t, filepath.Join(root, ".intentions"))) != "planning" {
		t.Error("refused write changed the file")
	}
	f := mustOK(t, run(t, "", "", "workspace", "pointer", other, "--at", root, "--force"), "force")
	if f.str("target") != "other" {
		t.Errorf("force: %v", f.json)
	}

	// Absolute when the workspace lies outside the pointer's tree.
	outside := t.TempDir()
	away := mustOK(t, run(t, "", "", "workspace", "pointer", wsDir, "--at", outside), "outside")
	if away.json["relative"] != false || !filepath.IsAbs(away.str("target")) {
		t.Errorf("outside: %v", away.json)
	}
	tx := textIn(t, outside, "workspace", "pointer", wsDir, "--at", outside)
	if !strings.Contains(tx.stdout, "machine-specific") {
		t.Errorf("absolute note missing:\n%s", tx.stdout)
	}

	// Usage guards.
	if r := run(t, "", "", "workspace", "pointer", wsDir, "--at", wsDir); r.code != 2 || !strings.Contains(errMsg(r), "the workspace itself") {
		t.Errorf("pointer at the workspace: %d %s", r.code, errMsg(r))
	}
	if r := run(t, "", "", "workspace", "pointer", wsDir, "--at", filepath.Join(root, "nope")); r.code != 2 || !strings.Contains(errMsg(r), "not a directory") {
		t.Errorf("--at missing: %d %s", r.code, errMsg(r))
	}
	nowhere := t.TempDir()
	if r := runIn(t, nowhere, "workspace", "pointer", "--at", nowhere); r.code == 0 {
		t.Error("no argument outside a workspace should fail")
	}
}

func TestInitPointer(t *testing.T) {
	root := t.TempDir()
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	root = real
	r := mustOK(t, runIn(t, root, "init", "./planning", "--pointer", "--author", ada, "--timezone", "UTC"), "init --pointer")
	if r.str("pointer") != filepath.Join(root, ".intentions") {
		t.Fatalf("pointer: %v", r.json)
	}
	if strings.TrimSpace(readFileAt(t, filepath.Join(root, ".intentions"))) != "planning" {
		t.Errorf("pointer file: %q", readFileAt(t, filepath.Join(root, ".intentions")))
	}
	w := mustOK(t, runIn(t, root, "workspace"), "workspace")
	if w.str("found_by") != "pointer" || w.str("root") != filepath.Join(root, "planning") {
		t.Errorf("discovery: %v", w.json)
	}
	// --pointer needs a directory other than the current one.
	if r := runIn(t, t.TempDir(), "init", "--pointer", "--author", ada); r.code != 2 || !strings.Contains(errMsg(r), "--pointer needs") {
		t.Errorf("pointer without dir: %d %s", r.code, errMsg(r))
	}
}

// runIn drives the CLI with the working directory set to dir.
func runIn(t *testing.T, dir string, args ...string) result {
	t.Helper()
	restore := chdir(t, dir)
	defer restore()
	return run(t, "", "", args...)
}

func textIn(t *testing.T, dir string, args ...string) result {
	t.Helper()
	restore := chdir(t, dir)
	defer restore()
	return text(t, "", args...)
}

func chdir(t *testing.T, dir string) func() {
	t.Helper()
	prev, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	return func() { _ = os.Chdir(prev) }
}

func readFileAt(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// commitmentFixture builds a workspace holding one tentative commitment
// between ada and the meeting room, and returns the ids.
func commitmentFixture(t *testing.T) (ws, cmt, intention string) {
	t.Helper()
	ws = initWS(t)
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", ada, "--duration", "PT4H", "--calendar", "2026-09/2026-12", "--clock", "13:00/17:00", "--conditional", "meeting", "--cadence", "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"), "ada supply")
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", room, "--duration", "PT8H", "--calendar", "2026-09/2026-12", "--clock", "08:00/18:00", "--cadence", "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"), "room supply")
	m := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "Review in room 3", "--duration", "PT1H", "--calendar", "2026-W38", "--activity", "meeting", "--party", room), "intention")
	s := mustOK(t, run(t, ws, "", "select", m.str("id"), "--candidate", "1", "--now", rnow), "select")
	return ws, s.json["commitment"].(map[string]any)["id"].(string), m.str("id")
}

const room = "https://example.com/rooms/3"

func TestCommitmentAnswer(t *testing.T) {
	ws, cmt, _ := commitmentFixture(t)
	// The owner's own entry is the default.
	r := mustOK(t, run(t, ws, "", "commitment", "accept", cmt, "--now", rnow), "accept")
	if r.str("party") != ada || r.str("status") != "accepted" {
		t.Fatalf("accept: %v", r.json)
	}
	parties := r.obj()["parties"].([]any)
	got := map[string]string{}
	for _, p := range parties {
		p := p.(map[string]any)
		got[p["uri"].(string)] = p["status"].(string)
	}
	if got[ada] != "accepted" || got[room] != "tentative" {
		t.Errorf("only the answering party changes: %v", got)
	}
	if r.str("version") == r.str("previous_version") {
		t.Error("a status change must change the version")
	}
	// Idempotence is refused, not written.
	if r := run(t, ws, "", "commitment", "accept", cmt, "--now", rnow); r.code != 2 || !strings.Contains(errMsg(r), "already accepted") {
		t.Errorf("re-accept: %d %s", r.code, errMsg(r))
	}
	// Declining is the same act with the other status.
	d := mustOK(t, run(t, ws, "", "commitment", "decline", cmt, "--now", rnow), "decline")
	if d.obj()["parties"].([]any)[0].(map[string]any)["status"] != "declined" && d.obj()["parties"].([]any)[1].(map[string]any)["status"] != "declined" {
		t.Errorf("decline: %v", d.obj()["parties"])
	}
	// A party the commitment does not list.
	if r := run(t, ws, "", "commitment", "accept", cmt, "--party", "https://example.com/people/bob", "--now", rnow); r.code != 2 || !strings.Contains(errMsg(r), "not a party") {
		t.Errorf("stranger: %d %s", r.code, errMsg(r))
	}
	// Another party of the commitment may be answered for explicitly.
	mustOK(t, run(t, ws, "", "commitment", "accept", cmt, "--party", room, "--now", rnow), "room accepts")
	// A cancelled commitment refuses every answer.
	mustOK(t, run(t, ws, "", "commitment", "cancel", cmt, "--now", rnow), "cancel")
	if r := run(t, ws, "", "commitment", "accept", cmt, "--now", rnow); r.code != 2 || !strings.Contains(errMsg(r), "is retired (cancelled)") {
		t.Errorf("answer after cancel: %d %s", r.code, errMsg(r))
	}
}

func TestCommitmentCancelFreesTheIntention(t *testing.T) {
	ws, cmt, in := commitmentFixture(t)
	before := mustOK(t, run(t, ws, "", "show", in), "intention before")
	if before.obj()["placement"] == nil {
		t.Fatal("fixture intention is not placed")
	}
	r := mustOK(t, run(t, ws, "", "commitment", "cancel", cmt, "--reason", "the room fell through", "--now", rnow), "cancel")
	if r.obj()["retired"].(map[string]any)["kind"] != "cancelled" || r.obj()["retired"].(map[string]any)["reason"] != "the room fell through" {
		t.Errorf("retirement: %v", r.obj()["retired"])
	}
	freed := r.json["freed"].(map[string]any)
	if freed["id"] != in {
		t.Fatalf("freed: %v", freed)
	}
	after := mustOK(t, run(t, ws, "", "show", in), "intention after")
	o := after.obj()
	if o["placement"] != nil || o["retired"] != nil || o["window"].(map[string]any)["calendar"] != "2026-W38" || o["stability"] != "tentative" {
		t.Errorf("freed intention: %v", o)
	}
	// It is resolvable again, and unresolved lists it.
	u := mustOK(t, run(t, ws, "", "unresolved", "--now", rnow), "unresolved")
	found := false
	for _, e := range u.json["entries"].([]any) {
		if e.(map[string]any)["id"] == in {
			found = true
		}
	}
	if !found {
		t.Errorf("freed intention absent from unresolved: %v", u.json)
	}
	mustOK(t, run(t, ws, "", "resolve", in, "--now", rnow), "resolve again")
	// Cancellation is terminal, and the resolution record is untouched.
	if r := run(t, ws, "", "commitment", "cancel", cmt, "--now", rnow); r.code != 2 || !strings.Contains(errMsg(r), "already retired") {
		t.Errorf("re-cancel: %d %s", r.code, errMsg(r))
	}
	if fi, _ := os.ReadDir(filepath.Join(ws, "resolutions")); len(fi) != 1 {
		t.Error("cancel touched the resolution record")
	}
}

func TestCommitmentShowAndList(t *testing.T) {
	ws, cmt, in := commitmentFixture(t)
	s := mustOK(t, run(t, ws, "", "commitment", "show", cmt, "--now", rnow), "show")
	if s.json["intention_resolved"].(map[string]any)["id"] != in || s.json["flags"] == nil {
		t.Errorf("show: %v", s.json)
	}
	if l := mustOK(t, run(t, ws, "", "commitment", "list"), "list"); int(l.json["count"].(float64)) != 1 {
		t.Errorf("list: %v", l.json)
	}
	if l := mustOK(t, run(t, ws, "", "commitment", "list", "--party", ada, "--status", "tentative"), "filter"); int(l.json["count"].(float64)) != 1 {
		t.Errorf("party+status filter: %v", l.json)
	}
	mustOK(t, run(t, ws, "", "commitment", "accept", cmt, "--now", rnow), "accept")
	if l := mustOK(t, run(t, ws, "", "commitment", "list", "--party", ada, "--status", "tentative"), "filter after accept"); int(l.json["count"].(float64)) != 0 {
		t.Errorf("status filter after accept: %v", l.json)
	}
	if l := mustOK(t, run(t, ws, "", "commitment", "list", "--intention", in), "by intention"); int(l.json["count"].(float64)) != 1 {
		t.Errorf("intention filter: %v", l.json)
	}
	if r := run(t, ws, "", "commitment", "list", "--status", "maybe"); r.code != 2 {
		t.Errorf("bad status: %d", r.code)
	}
	// Cancelled ones are listed only on request.
	mustOK(t, run(t, ws, "", "commitment", "cancel", cmt, "--now", rnow), "cancel")
	if l := mustOK(t, run(t, ws, "", "commitment", "list"), "active"); int(l.json["count"].(float64)) != 0 {
		t.Errorf("cancelled still active: %v", l.json)
	}
	if l := mustOK(t, run(t, ws, "", "commitment", "list", "--cancelled"), "cancelled"); int(l.json["count"].(float64)) != 1 {
		t.Errorf("cancelled list: %v", l.json)
	}
	if r := run(t, ws, "", "commitment", "show", in); r.code != 2 || !strings.Contains(errMsg(r), "not a commitment") {
		t.Errorf("show an intention: %d %s", r.code, errMsg(r))
	}
}

// writeImport hand-writes an imported commitment: there is no import verb
// yet, and an import is the only commitment with no intention behind it.
func writeImport(t *testing.T, ws, id, start, duration, status string, extra string) string {
	t.Helper()
	body := "id: " + id + "\nparties:\n  - uri: " + ada + "\n    status: " + status +
		"\nplacement:\n  start: " + start + "\n  duration: " + duration +
		"\norigin: import\ntitle: Imported\n" + extra +
		"source:\n  author: " + ada + "\ntimestamp: " + rnow + "\nacknowledgements: []\n"
	if err := os.WriteFile(filepath.Join(ws, "commitments", id+".yaml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	mustOK(t, run(t, ws, "", "index"), "reindex after import")
	return id
}

// TestPartyOccupancyIsPerParty covers capacity: a decline frees the decliner
// and nobody else, and the subject's own decline frees nothing while their
// intention's placement stands.
func TestPartyOccupancyIsPerParty(t *testing.T) {
	ws, cmt, in := commitmentFixture(t)
	// The fixture placed a one-hour meeting at 13:00 on 2026-09-14, leaving
	// three of ada's four meeting hours that day.
	fits := func(what string, dur string) bool {
		t.Helper()
		x := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", what, "--duration", dur, "--calendar", "2026-09-14", "--activity", "meeting"), "add "+what)
		r := mustOK(t, run(t, ws, "", "resolve", x.str("id"), "--now", rnow), "resolve "+what)
		mustOK(t, run(t, ws, "", "intention", "retire", x.str("id"), "--kind", "abandoned", "--now", rnow), "tidy "+what)
		return len(r.json["candidates"].([]any)) > 0
	}
	if fits("four hours", "PT4H") {
		t.Fatal("the placed hour should already have consumed capacity")
	}
	if !fits("three hours", "PT3H") {
		t.Fatal("three of four hours should remain")
	}
	// The subject declines their own arrangement: the intention's placement
	// still consumes the hour, so nothing is freed.
	mustOK(t, run(t, ws, "", "commitment", "decline", cmt, "--now", rnow), "subject declines")
	if fits("four hours after decline", "PT4H") {
		t.Error("a subject's decline freed an hour their own placement still occupies")
	}
	// Cancelling clears the placement, and only then is the hour free.
	mustOK(t, run(t, ws, "", "commitment", "cancel", cmt, "--now", rnow), "cancel")
	mustOK(t, run(t, ws, "", "intention", "retire", in, "--kind", "abandoned", "--now", rnow), "retire freed intention")
	if !fits("four hours after cancel", "PT4H") {
		t.Error("cancelling did not free the hour")
	}
}

// TestDeclinedImportFreesTheHour covers the other origin: an import names no
// intention, so declining it frees the decliner's time outright.
func TestDeclinedImportFreesTheHour(t *testing.T) {
	ws := initWS(t)
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", ada, "--duration", "PT4H", "--calendar", "2026-09/2026-12", "--clock", "13:00/17:00", "--conditional", "meeting", "--cadence", "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"), "supply")
	fits := func(what, dur string) bool {
		t.Helper()
		x := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", what, "--duration", dur, "--calendar", "2026-09-14", "--activity", "meeting"), "add")
		r := mustOK(t, run(t, ws, "", "resolve", x.str("id"), "--now", rnow), "resolve")
		mustOK(t, run(t, ws, "", "intention", "retire", x.str("id"), "--kind", "abandoned", "--now", rnow), "tidy")
		return len(r.json["candidates"].([]any)) > 0
	}
	id := writeImport(t, ws, "cmt_01a07700-0000-7000-8000-00000000ab01", "2026-09-14T13:00:00+10:00", "PT1H", "tentative", "")
	if fits("four hours", "PT4H") {
		t.Fatal("a tentative import should consume the hour")
	}
	mustOK(t, run(t, ws, "", "commitment", "decline", id, "--now", rnow), "decline the import")
	if !fits("four hours after decline", "PT4H") {
		t.Error("declining an import did not free the hour")
	}
	// And nothing is flagged, because no plan disagrees with it.
	c := mustOK(t, run(t, ws, "", "check", "--now", rnow), "check")
	for _, f := range c.json["flags"].([]any) {
		if f.(map[string]any)["kind"] == "party-declined" {
			t.Errorf("an import raised party-declined: %v", f)
		}
	}
}

// TestRankReadsTheResolvingSubject covers the ladder: the rungs read the
// subject's own entry, and a commitment that does not occupy them is neither
// displaced nor allowed to raise a rank.
func TestRankReadsTheResolvingSubject(t *testing.T) {
	ws, cmt, _ := commitmentFixture(t)
	rankAt13 := func(what string) (float64, []any) {
		t.Helper()
		x := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", what, "--duration", "PT1H", "--calendar", "2026-09-14", "--clock", "13:00/14:00", "--activity", "meeting"), "add")
		r := mustOK(t, run(t, ws, "", "resolve", x.str("id"), "--now", rnow), "resolve")
		mustOK(t, run(t, ws, "", "intention", "retire", x.str("id"), "--kind", "abandoned", "--now", rnow), "tidy")
		cands := r.json["candidates"].([]any)
		if len(cands) == 0 {
			t.Fatalf("%s: no candidate to rank: %v", what, r.json)
		}
		c := cands[0].(map[string]any)
		return c["rank"].(float64), c["displaces"].([]any)
	}
	// The subject is tentative on the commitment: rung 2.
	if rank, disp := rankAt13("against tentative"); rank != 2 || len(disp) == 0 {
		t.Errorf("tentative subject: rank %v displaces %v", rank, disp)
	}
	// The room accepts; the subject is still tentative, so the rung is still 2.
	mustOK(t, run(t, ws, "", "commitment", "accept", cmt, "--party", room, "--now", rnow), "room accepts")
	if rank, _ := rankAt13("counterparty accepted"); rank != 2 {
		t.Errorf("another party's acceptance raised the subject's rung: %v", rank)
	}
	// The subject accepts: rung 3.
	mustOK(t, run(t, ws, "", "commitment", "accept", cmt, "--now", rnow), "subject accepts")
	if rank, _ := rankAt13("subject accepted"); rank != 3 {
		t.Errorf("subject accepted: rank %v", rank)
	}
}

func TestDeclinedImportIsNotDisplaced(t *testing.T) {
	ws := initWS(t)
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", ada, "--duration", "PT4H", "--calendar", "2026-09/2026-12", "--clock", "13:00/17:00", "--conditional", "meeting", "--cadence", "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"), "supply")
	id := writeImport(t, ws, "cmt_01a07700-0000-7000-8000-00000000ab02", "2026-09-14T13:00:00+10:00", "PT1H", "declined", "")
	x := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "Over the declined hour", "--duration", "PT1H", "--calendar", "2026-09-14", "--clock", "13:00/14:00", "--activity", "meeting"), "add")
	r := mustOK(t, run(t, ws, "", "resolve", x.str("id"), "--now", rnow), "resolve")
	c := r.json["candidates"].([]any)[0].(map[string]any)
	if c["rank"].(float64) != 1 || len(c["displaces"].([]any)) != 0 {
		t.Errorf("a declined commitment was displaced: rank %v displaces %v", c["rank"], c["displaces"])
	}
	_ = id
}

// TestPartyDeclinedFlag covers the seventh kind.
func TestPartyDeclinedFlag(t *testing.T) {
	ws, cmt, in := commitmentFixture(t)
	find := func(r result, subject string) map[string]any {
		t.Helper()
		for _, f := range r.json["flags"].([]any) {
			f := f.(map[string]any)
			if f["kind"] == "party-declined" && f["subject"] == subject {
				return f
			}
		}
		return nil
	}
	// No decline, no flag.
	if find(mustOK(t, run(t, ws, "", "check", "--now", rnow), "check"), cmt) != nil {
		t.Fatal("flagged with nothing declined")
	}
	// The subject declines their own placed plan: on both objects.
	mustOK(t, run(t, ws, "", "commitment", "decline", cmt, "--now", rnow), "subject declines")
	c := mustOK(t, run(t, ws, "", "check", "--now", rnow), "check")
	onCmt, onInt := find(c, cmt), find(c, in)
	if onCmt == nil || onInt == nil {
		t.Fatalf("flag missing on one side: %v", c.json["flags"])
	}
	if onCmt["counterpart"] != in || onInt["counterpart"] != cmt {
		t.Errorf("counterparts: %v %v", onCmt, onInt)
	}
	if !strings.Contains(onCmt["detail"].(string), "the subject") {
		t.Errorf("detail should name the subject: %q", onCmt["detail"])
	}
	// Acknowledging suppresses it; the placement and the status stand.
	mustOK(t, run(t, ws, "", "acknowledge", in, "--kind", "party-declined", "--counterpart", cmt, "--reason", "going ahead anyway", "--now", rnow), "acknowledge")
	if find(mustOK(t, run(t, ws, "", "check", "--now", rnow), "check"), in) != nil {
		t.Error("acknowledgement did not suppress the flag")
	}
	if find(mustOK(t, run(t, ws, "", "check", "--now", rnow), "check"), cmt) == nil {
		t.Error("acknowledging one side silenced the other")
	}
	// A reversal changes the commitment's projection: the acknowledgement
	// lapses, and the flag is gone anyway because nobody is declined.
	mustOK(t, run(t, ws, "", "commitment", "accept", cmt, "--now", rnow), "reverse")
	after := mustOK(t, run(t, ws, "", "check", "--now", rnow), "check")
	if find(after, in) != nil || find(after, cmt) != nil {
		t.Errorf("flag survived the reversal: %v", after.json["flags"])
	}
	// A counterparty's decline reads differently.
	mustOK(t, run(t, ws, "", "commitment", "decline", cmt, "--party", room, "--now", rnow), "room declines")
	f := find(mustOK(t, run(t, ws, "", "check", "--now", rnow), "check"), cmt)
	if f == nil || !strings.Contains(f["detail"].(string), "a counterparty") {
		t.Errorf("counterparty detail: %v", f)
	}
	// Cancelling clears the placement, so the disagreement is gone.
	mustOK(t, run(t, ws, "", "commitment", "cancel", cmt, "--now", rnow), "cancel")
	if find(mustOK(t, run(t, ws, "", "check", "--now", rnow), "check"), cmt) != nil {
		t.Error("flag survived cancellation")
	}
}

// --- align-with-resolution-additions ---------------------------------------

func TestOnePlanningHorizon(t *testing.T) {
	ws := initWS(t)
	body := readFile(t, ws, "intentions.yaml")
	if strings.Contains(body, "generation:") || !strings.Contains(body, "horizon: P4W") {
		t.Errorf("init wrote a generation section:\n%s", body)
	}
	if r := run(t, "", "", "init", filepath.Join(t.TempDir(), "x"), "--author", ada, "--generation-horizon", "P2W"); r.code != 2 {
		t.Errorf("--generation-horizon should be unknown: %d", r.code)
	}
	// resolver.horizon governs generation as well as resolution.
	ws2 := initWS(t, "--horizon", "P1W")
	mustOK(t, run(t, ws2, "", "availability", "add", "--now", rnow, "--subject", ada, "--duration", "PT2H", "--calendar", "2026-09/2026-12", "--clock", "09:00/11:00", "--cadence", "FREQ=WEEKLY;BYDAY=TU"), "supply")
	rec := mustOK(t, run(t, ws2, "", "intention", "add", "--now", rnow, "--title", "Weekly", "--duration", "PT1H", "--calendar", "2026-09/2026-12", "--cadence", "FREQ=WEEKLY;BYDAY=TU"), "recurring")
	g := mustOK(t, run(t, ws2, "", "generate", "--now", rnow), "generate")
	if int(g.json["count"].(float64)) != 1 {
		t.Errorf("a one-week horizon should generate one instance, got %v", g.json["count"])
	}
	_ = rec
	// A stale generation.horizon is ignored and reported.
	cfg := filepath.Join(ws, "intentions.yaml")
	old := readFileAt(t, cfg)
	if err := os.WriteFile(cfg, []byte(old+"generation:\n  horizon: P2W\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	v := mustOK(t, run(t, ws, "", "validate"), "validate")
	found := false
	for _, f := range v.json["findings"].([]any) {
		f := f.(map[string]any)
		if f["severity"] == "info" && strings.Contains(f["message"].(string), "generation.horizon") {
			found = true
		}
	}
	if !found {
		t.Errorf("stale generation.horizon not reported: %v", v.json["findings"])
	}
	if v.json["ok"] != true {
		t.Error("a stale key should not be an error")
	}
}

func TestRangedDurationShrinksToFit(t *testing.T) {
	ws := initWS(t)
	// One hour of supply on the Monday, nothing else that week.
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", ada, "--duration", "PT1H", "--calendar", "2026-09-14", "--clock", "09:00/10:00"), "supply")
	// A nominal ninety minutes that will not fit, with a floor of one hour.
	a := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "Ranged", "--duration", "PT90M:PT1H:PT2H", "--calendar", "2026-09-14"), "add")
	r := mustOK(t, run(t, ws, "", "resolve", a.str("id"), "--now", rnow), "resolve")
	cands := r.json["candidates"].([]any)
	if len(cands) == 0 {
		t.Fatalf("a ranged duration should be offered shorter: %v", r.json)
	}
	for _, c := range cands {
		if c.(map[string]any)["duration"] != "PT1H" {
			t.Errorf("candidate duration: %v", c)
		}
	}
	// Selecting places what was offered, not the nominal.
	s := mustOK(t, run(t, ws, "", "select", a.str("id"), "--candidate", "1", "--now", rnow), "select")
	if s.json["intention"].(map[string]any)["placement"].(map[string]any)["duration"] != "PT1H" {
		t.Errorf("placement duration: %v", s.json["intention"])
	}
	// A nominal that fits is never shortened.
	b := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "Fits", "--duration", "PT30M:PT15M:PT1H", "--calendar", "2026-09-15", "--clock", "09:00/10:00"), "add b")
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", ada, "--duration", "PT1H", "--calendar", "2026-09-15", "--clock", "09:00/10:00"), "supply b")
	rb := mustOK(t, run(t, ws, "", "resolve", b.str("id"), "--now", rnow), "resolve b")
	for _, c := range rb.json["candidates"].([]any) {
		if c.(map[string]any)["duration"] != "PT30M" {
			t.Errorf("nominal should be kept: %v", c)
		}
	}
	// Nothing below min is offered.
	c := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "Too long", "--duration", "PT4H:PT3H:PT5H", "--calendar", "2026-09-14"), "add c")
	rc := mustOK(t, run(t, ws, "", "resolve", c.str("id"), "--now", rnow), "resolve c")
	if len(rc.json["candidates"].([]any)) != 0 || !strings.Contains(rc.str("reason"), "PT3H") {
		t.Errorf("below min should not be offered: %v", rc.json)
	}
}

func TestPersonalAvailabilityIsNotSharedSupply(t *testing.T) {
	ws := initWS(t)
	rob := "https://example.com/people/rob"
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", rob, "--duration", "PT4H", "--calendar", "2026-09-14", "--clock", "09:00/13:00"), "rob's personal supply")
	// Ada's own intention cannot draw on Rob's personal capacity.
	a := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "Ada alone", "--duration", "PT1H", "--calendar", "2026-09-14"), "add")
	r := mustOK(t, run(t, ws, "", "resolve", a.str("id"), "--now", rnow), "resolve")
	if len(r.json["candidates"].([]any)) != 0 {
		t.Fatalf("Rob's personal availability was used as Ada's supply: %v", r.json)
	}
	// Naming Rob a party makes it visible as his supply, and Ada still needs her own.
	b := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "With Rob", "--duration", "PT1H", "--calendar", "2026-09-14", "--party", rob), "add b")
	rb := mustOK(t, run(t, ws, "", "resolve", b.str("id"), "--now", rnow), "resolve b")
	if !strings.Contains(rb.str("reason"), ada) {
		t.Errorf("Rob's supply should now be visible, leaving Ada without: %v", rb.json)
	}
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", ada, "--duration", "PT4H", "--calendar", "2026-09-14", "--clock", "09:00/13:00"), "ada's supply")
	rb2 := mustOK(t, run(t, ws, "", "resolve", b.str("id"), "--now", rnow), "resolve b2")
	if len(rb2.json["candidates"].([]any)) == 0 {
		t.Errorf("a party's personal availability should be visible: %v", rb2.json)
	}
	// The real correction: a resolver at a wider scope no longer excludes the
	// subject's and parties' own personal capacity by rank.
	wide := mustOK(t, run(t, ws, "", "resolve", b.str("id"), "--scope", "organisation", "--now", rnow), "resolve at organisation scope")
	if len(wide.json["candidates"].([]any)) == 0 {
		t.Errorf("a wider resolver scope should still see the subject's own personal availability: %v", wide.json)
	}
	// Widening the scope makes it supply for anyone the resolver may see.
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", "https://example.com/rooms/9", "--duration", "PT8H", "--calendar", "2026-09-15", "--clock", "09:00/17:00", "--scope", "organisation"), "shared room")
	c := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "Uses the shared room", "--duration", "PT1H", "--calendar", "2026-09-15", "--party", "https://example.com/rooms/9"), "add c")
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", ada, "--duration", "PT8H", "--calendar", "2026-09-15", "--clock", "09:00/17:00"), "ada tuesday")
	if rc := mustOK(t, run(t, ws, "", "resolve", c.str("id"), "--now", rnow), "resolve c"); len(rc.json["candidates"].([]any)) == 0 {
		t.Errorf("organisation scope should be visible: %v", rc.json)
	}
}

func TestReplacementCarriesTheCommitment(t *testing.T) {
	ws, cmt, in := commitmentFixture(t)
	mustOK(t, run(t, ws, "", "commitment", "accept", cmt, "--now", rnow), "accept")
	r := mustOK(t, run(t, ws, "", "select", in, "--candidate", "2", "--replace", "--now", rnow), "replace")
	// The old commitment is cancelled, naming the new resolution.
	old := mustOK(t, run(t, ws, "", "show", cmt), "old commitment").obj()
	ret, _ := old["retired"].(map[string]any)
	if ret == nil || ret["kind"] != "cancelled" || !strings.Contains(ret["reason"].(string), r.json["resolution"].(map[string]any)["id"].(string)) {
		t.Fatalf("old commitment: %v", old["retired"])
	}
	// It still records who had accepted.
	accepted := false
	for _, p := range old["parties"].([]any) {
		if p.(map[string]any)["status"] == "accepted" {
			accepted = true
		}
	}
	if !accepted {
		t.Error("the retired file should still show who had accepted")
	}
	// A fresh commitment carries the new placement with everyone tentative.
	fresh, _ := r.json["commitment"].(map[string]any)
	if fresh == nil || fresh["id"] == cmt {
		t.Fatalf("no fresh commitment: %v", r.json["commitment"])
	}
	for _, p := range fresh["parties"].([]any) {
		if p.(map[string]any)["status"] != "tentative" {
			t.Errorf("fresh commitment party: %v", p)
		}
	}
	if fresh["placement"].(map[string]any)["start"] != r.json["candidate"].(map[string]any)["start"].(string)+"[Australia/Melbourne]" {
		t.Errorf("fresh commitment placement: %v", fresh["placement"])
	}
	if r.json["cancelled_commitment"].(map[string]any)["id"] != cmt {
		t.Errorf("result should name the cancelled commitment: %v", r.json["cancelled_commitment"])
	}
	// Only one live commitment remains.
	if l := mustOK(t, run(t, ws, "", "commitment", "list"), "list"); int(l.json["count"].(float64)) != 1 {
		t.Errorf("live commitments: %v", l.json)
	}
}

// --- align-with-untracked-parties ------------------------------------------

const external = "mailto:someone@another-company.example"

// TestUntrackedPartyResolves covers the supply half: a party the workspace
// holds nothing for constrains nothing, and the record says so.
func TestUntrackedPartyResolves(t *testing.T) {
	ws := initWS(t)
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", ada, "--duration", "PT4H", "--calendar", "2026-09/2026-12", "--clock", "13:00/17:00", "--conditional", "meeting", "--cadence", "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"), "supply")
	a := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "Call the supplier", "--duration", "PT1H", "--calendar", "2026-W38", "--activity", "meeting", "--party", external), "add")
	r := mustOK(t, run(t, ws, "", "resolve", a.str("id"), "--now", rnow), "resolve")
	if len(r.json["candidates"].([]any)) == 0 {
		t.Fatalf("an untracked party blocked resolution: %v", r.json)
	}
	if r.json["no_supply"] != nil {
		t.Errorf("untracked party reported as missing supply: %v", r.json["no_supply"])
	}
	if p, _ := r.json["presumed"].([]any); len(p) != 1 || p[0] != external {
		t.Errorf("presumed: %v", r.json["presumed"])
	}
	// The record carries the presumption, and it is outside the projection.
	s := mustOK(t, run(t, ws, "", "select", a.str("id"), "--candidate", "1", "--now", rnow), "select")
	rec := s.json["resolution"].(map[string]any)
	pres := rec["presumed"].([]any)
	if len(pres) != 1 || pres[0] != external {
		t.Fatalf("record presumed: %v", rec)
	}
	body := readFile(t, ws, "resolutions/"+rec["id"].(string)+".yaml")
	if !strings.Contains(body, "presumed:\n  - "+external) {
		t.Errorf("presumed not written after supply:\n%s", body)
	}
	before := rec["version"].(string)
	v := mustOK(t, run(t, ws, "", "version-of", rec["id"].(string), "--projection"), "projection")
	if strings.Contains(v.stdout, "presumed") {
		t.Errorf("presumed entered the projection:\n%s", v.stdout)
	}
	if v.str("version") != before {
		t.Errorf("version moved: %s vs %s", v.str("version"), before)
	}
	// The commitment carries the external party tentative, as any party.
	cmt := s.json["commitment"].(map[string]any)
	found := false
	for _, p := range cmt["parties"].([]any) {
		p := p.(map[string]any)
		if p["uri"] == external && p["status"] == "tentative" {
			found = true
		}
	}
	if !found {
		t.Errorf("commitment parties: %v", cmt["parties"])
	}
}

// TestUntrackedPartyStillOccupies covers the occupancy half: the workspace
// knows what it has already asked of them, so it cannot double-book them.
func TestUntrackedPartyStillOccupies(t *testing.T) {
	ws := initWS(t)
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", ada, "--duration", "PT4H", "--calendar", "2026-09/2026-12", "--clock", "13:00/17:00", "--conditional", "meeting", "--cadence", "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"), "supply")
	first := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "First call", "--duration", "PT1H", "--calendar", "2026-09-14", "--clock", "13:00/14:00", "--activity", "meeting", "--party", external), "add first")
	s1 := mustOK(t, run(t, ws, "", "select", first.str("id"), "--candidate", "1", "--now", rnow), "select first")
	cmt := s1.json["commitment"].(map[string]any)["id"].(string)
	// A second meeting with the same external person at the same hour is
	// displacement, not nothing.
	second := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "Second call", "--duration", "PT1H", "--calendar", "2026-09-14", "--clock", "13:00/14:00", "--activity", "meeting", "--party", external), "add second")
	r := mustOK(t, run(t, ws, "", "resolve", second.str("id"), "--now", rnow), "resolve second")
	c := r.json["candidates"].([]any)[0].(map[string]any)
	if c["rank"].(float64) == 1 || !strings.Contains(fmt.Sprint(c["displaces"]), cmt) {
		t.Fatalf("an untracked party was double-booked silently: %v", c)
	}
	// Declining frees them, per party.
	mustOK(t, run(t, ws, "", "commitment", "decline", cmt, "--party", external, "--now", rnow), "external declines")
	third := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "Third call", "--duration", "PT1H", "--calendar", "2026-09-15", "--clock", "13:00/14:00", "--activity", "meeting", "--party", external), "add third")
	r3 := mustOK(t, run(t, ws, "", "resolve", third.str("id"), "--now", rnow), "resolve third")
	c3 := r3.json["candidates"].([]any)[0].(map[string]any)
	if c3["rank"].(float64) != 1 {
		t.Errorf("a declined untracked party should free the hour: %v", c3)
	}
}

// TestTrackedPartyStillAnswers: once the workspace holds anything for a
// party, an absence of eligible supply is their own answer.
func TestTrackedPartyStillAnswers(t *testing.T) {
	ws := initWS(t)
	rob := "https://example.com/people/rob"
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", ada, "--duration", "PT4H", "--calendar", "2026-09-14", "--clock", "13:00/17:00"), "ada")
	a := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "With Rob", "--duration", "PT1H", "--calendar", "2026-09-14", "--party", rob), "add")
	if r := mustOK(t, run(t, ws, "", "resolve", a.str("id"), "--now", rnow), "untracked"); len(r.json["candidates"].([]any)) == 0 {
		t.Fatalf("untracked Rob should not block: %v", r.json)
	}
	// A record for another week makes him tracked, and now he answers.
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", rob, "--duration", "PT2H", "--calendar", "2026-W40", "--clock", "09:00/11:00"), "rob elsewhere")
	r := mustOK(t, run(t, ws, "", "resolve", a.str("id"), "--now", rnow), "tracked")
	if len(r.json["candidates"].([]any)) != 0 || !strings.Contains(r.str("reason"), rob) {
		t.Errorf("a tracked party with nothing eligible should answer: %v", r.json)
	}
	if r.json["presumed"] != nil {
		t.Errorf("a tracked party is not presumed: %v", r.json["presumed"])
	}
	// And a retired record still counts as tracked.
	av := mustOK(t, run(t, ws, "", "availability", "list", "--subject", rob), "list").json["availability"].([]any)[0].(map[string]any)
	mustOK(t, run(t, ws, "", "availability", "retire", av["id"].(string), "--kind", "retracted", "--now", rnow), "retire")
	r2 := mustOK(t, run(t, ws, "", "resolve", a.str("id"), "--now", rnow), "still tracked")
	if len(r2.json["candidates"].([]any)) != 0 || r2.json["presumed"] != nil {
		t.Errorf("a retired record should still track: %v", r2.json)
	}
}

// --- ground-every-intention ------------------------------------------------

func TestEveryIntentionReachesATerminus(t *testing.T) {
	ws := initWS(t)
	// A workspace with no terminus: the add is accepted and warns.
	a := addIntention(t, ws, "--title", "A", "--duration", "PT1H", "--calendar", "2026-W40")
	fs, _ := a.json["findings"].([]any)
	if len(fs) != 1 {
		t.Fatalf("unserved add findings: %v", a.json)
	}
	if f := fs[0].(map[string]any); f["code"] != "unserved" || f["severity"] != "warning" || f["id"] != a.str("id") || !strings.Contains(f["message"].(string), "add one first") {
		t.Errorf("unserved finding: %v", f)
	}
	// A harness drafts a terminus: accepted tentative, reported as a draft.
	d := addIntention(t, ws, "--title", "being someone who follows through", "--harness", "claude")
	if d.obj()["stability"] != "tentative" {
		t.Errorf("draft: %v", d.json)
	}
	if fs, _ := d.json["findings"].([]any); len(fs) != 1 || fs[0].(map[string]any)["code"] != "draft_terminus" || fs[0].(map[string]any)["severity"] != "info" {
		t.Errorf("draft finding: %v", d.json)
	}
	// Reaching only a draft names the command the person runs.
	b := addIntention(t, ws, "--title", "B", "--duration", "PT1H", "--serves", d.str("id")+":for-the-sake-of")
	if fs, _ := b.json["findings"].([]any); len(fs) != 1 || !strings.Contains(fs[0].(map[string]any)["message"].(string), "intentions intention firm "+d.str("id")) {
		t.Errorf("draft chain: %v", b.json)
	}
	// A harness cannot firm the terminus, with or without a policy.
	p := addIntention(t, ws, "--title", "Small things may be firmed", "--auto-firm", "max_duration=PT30M")
	if r := run(t, ws, "", "intention", "firm", d.str("id"), "--harness", "claude"); r.code != 2 || !strings.Contains(errMsg(r), "person's word") {
		t.Errorf("harness firms terminus: %d %s", r.code, errMsg(r))
	}
	if r := run(t, ws, "", "intention", "firm", d.str("id"), "--harness", "claude", "--policy", p.str("id")); r.code != 2 || !strings.Contains(errMsg(r), "no policy applies to a terminus") {
		t.Errorf("policy on terminus: %d %s", r.code, errMsg(r))
	}
	if r := run(t, ws, "", "intention", "add", "--title", "T2", "--stability", "firm", "--harness", "claude"); r.code != 2 {
		t.Errorf("harness adds firm terminus: %d %s", r.code, errMsg(r))
	}
	if strings.Contains(readFile(t, ws, d.str("path")), "stability: firm") {
		t.Error("terminus changed after refusal")
	}
	// The person firms it: no findings, and B is now served.
	f := mustOK(t, run(t, ws, "", "intention", "firm", d.str("id")), "person firms terminus")
	if _, has := f.json["findings"]; has || f.obj()["stability"] != "firm" {
		t.Errorf("person firm: %v", f.json)
	}
	if _, has := f.obj()["firmed_under"]; has {
		t.Error("firmed_under on a terminus")
	}
	// The policy is a terminus too, and a draft until the person firms it.
	mustOK(t, run(t, ws, "", "intention", "firm", p.str("id")), "person firms policy")
	// A serves an intention that reaches the terminus: edit closes the chain, result is clean.
	e := mustOK(t, run(t, ws, "", "intention", "edit", a.str("id"), "--serves", b.str("id")+":in-order-to"), "edit closes chain")
	if _, has := e.json["findings"]; has {
		t.Errorf("served edit: %v", e.json)
	}
	v := run(t, ws, "", "validate")
	if v.code != 0 {
		t.Fatalf("validate: %d %s", v.code, v.stderr)
	}
	for _, x := range v.json["findings"].([]any) {
		if c := x.(map[string]any)["code"]; c == "unserved" || c == "draft_terminus" {
			t.Errorf("still reported: %v", x)
		}
	}
	// Text mode prints the finding after the confirmation.
	tx := text(t, ws, "intention", "add", "--title", "C", "--duration", "PT1H")
	if tx.code != 0 || !strings.Contains(tx.stdout, "Created ") || !strings.Contains(tx.stdout, "  warning unserved: ") || !strings.Contains(tx.stdout, "--serves "+d.str("id")+":for-the-sake-of") {
		t.Errorf("text findings:\n%s", tx.stdout)
	}
}

func TestPolicyWithdrawal(t *testing.T) {
	ws := initWS(t)
	tt := addIntention(t, ws, "--title", "being someone who follows through")
	mustOK(t, run(t, ws, "", "intention", "firm", tt.str("id")), "firm terminus")
	p := addIntention(t, ws, "--title", "Small things may be firmed", "--auto-firm", "max_duration=PT30M")
	mustOK(t, run(t, ws, "", "intention", "firm", p.str("id")), "firm policy")
	a := addIntention(t, ws, "--title", "A", "--duration", "PT20M", "--serves", tt.str("id")+":for-the-sake-of")
	mustOK(t, run(t, ws, "", "intention", "firm", a.str("id"), "--harness", "claude", "--policy", p.str("id")), "harness firms under policy")
	if v := run(t, ws, "", "validate"); v.code != 0 || int(v.json["counts"].(map[string]any)["error"].(float64)) != 0 {
		t.Fatalf("clean before withdrawal: %v", v.json["findings"])
	}
	// Suspend the policy: what rested on it is in error, with the ways out.
	mustOK(t, run(t, ws, "", "intention", "edit", p.str("id"), "--stability", "tentative"), "suspend policy")
	v := run(t, ws, "", "validate")
	found := false
	for _, x := range v.json["findings"].([]any) {
		f := x.(map[string]any)
		if f["code"] == "firmed_under_target" && f["id"] == a.str("id") {
			found = true
			if f["severity"] != "error" || !strings.Contains(f["message"].(string), "set tentative") || !strings.Contains(f["message"].(string), "intentions intention firm "+a.str("id")) {
				t.Errorf("withdrawn finding: %v", f)
			}
		}
	}
	if !found || v.code != 4 {
		t.Errorf("suspended policy not reported: %d %v", v.code, v.json["findings"])
	}
	// The person re-firms by their own act and the error clears.
	mustOK(t, run(t, ws, "", "intention", "edit", a.str("id"), "--stability", "tentative"), "unfirm")
	mustOK(t, run(t, ws, "", "intention", "firm", a.str("id")), "person re-firms")
	if v := run(t, ws, "", "validate"); v.code != 0 {
		t.Errorf("after re-firm: %v", v.json["findings"])
	}
}

// --- add-desire --------------------------------------------------------------

func TestDesires(t *testing.T) {
	ws := initWS(t)
	if _, err := os.Stat(filepath.Join(ws, "desires")); err != nil {
		t.Error("init did not create desires/")
	}
	// A passing remark: no why, no when, no warning.
	d := mustOK(t, run(t, ws, "", "desire", "add", "--title", "call the accountant", "--activity", "admin", "--harness", "claude"), "desire add")
	if d.json["created"] != true || !strings.HasPrefix(d.str("id"), "des_") || d.str("path") != "desires/"+d.str("id")+".yaml" {
		t.Fatalf("add: %v", d.json)
	}
	if _, has := d.json["findings"]; has {
		t.Errorf("a desire warned: %v", d.json)
	}
	if v := run(t, ws, "", "validate"); v.code != 0 || int(v.json["counts"].(map[string]any)["warning"].(float64)) != 0 {
		t.Errorf("validate after desire add: %v", v.json["findings"])
	}
	// The generic show reads it; unresolved and check ignore it.
	if r := run(t, ws, "", "show", d.str("id")); r.code != 0 || r.str("type") != "desire" {
		t.Errorf("show: %d %v", r.code, r.json)
	}
	if u := run(t, ws, "", "unresolved"); int(u.json["count"].(float64)) != 0 {
		t.Errorf("unresolved lists a desire: %v", u.json)
	}
	// Prose edit leaves the version; a serves edit moves it. In-order-to refused.
	e := mustOK(t, run(t, ws, "", "desire", "edit", d.str("id"), "--description", "mentioned on the way out"), "prose edit")
	if e.json["projection_changed"] != false {
		t.Errorf("prose edit moved the version: %v", e.json)
	}
	tt := addIntention(t, ws, "--title", "being someone who keeps their affairs in order", "--harness", "claude")
	if r := run(t, ws, "", "desire", "edit", d.str("id"), "--serves", tt.str("id")+":in-order-to"); r.code != 2 || !strings.Contains(errMsg(r), "for-the-sake-of") {
		t.Errorf("in-order-to: %d %s", r.code, errMsg(r))
	}
	e = mustOK(t, run(t, ws, "", "desire", "edit", d.str("id"), "--serves", tt.str("id")+":for-the-sake-of"), "serves edit")
	if e.json["projection_changed"] != true {
		t.Errorf("serves edit left the version: %v", e.json)
	}
	s := mustOK(t, run(t, ws, "", "desire", "show", d.str("id")), "desire show")
	if sr := s.json["serves_resolved"].([]any); len(sr) != 1 || sr[0].(map[string]any)["stability"] != "tentative" {
		t.Errorf("serves_resolved: %v", s.json["serves_resolved"])
	}
	// Bare adoption refused; adoption with a when carries the unserved finding (the terminus is a draft).
	bare := mustOK(t, run(t, ws, "", "desire", "add", "--title", "learn the cello"), "bare desire")
	if r := run(t, ws, "", "desire", "adopt", bare.str("id")); r.code != 2 || !strings.Contains(errMsg(r), "a why") {
		t.Errorf("bare adopt: %d %s", r.code, errMsg(r))
	}
	if r := run(t, ws, "", "desire", "retire", bare.str("id"), "--kind", "adopted"); r.code != 2 {
		t.Errorf("retire as adopted: %d %s", r.code, errMsg(r))
	}
	a := mustOK(t, run(t, ws, "", "desire", "adopt", d.str("id"), "--duration", "PT30M", "--calendar", "2026-W40", "--harness", "claude"), "adopt")
	in := a.json["intention"].(map[string]any)
	de := a.json["desire"].(map[string]any)
	inObj := in["object"].(map[string]any)
	if !strings.HasPrefix(in["id"].(string), "int_") || inObj["stability"] != "tentative" || inObj["title"] != "call the accountant" || inObj["activity"] != "admin" || inObj["duration"] != "PT30M" || inObj["description"] != "mentioned on the way out" {
		t.Errorf("adopted intention: %v", inObj)
	}
	if ret := de["object"].(map[string]any)["retired"].(map[string]any); ret["kind"] != "adopted" || ret["adopted_as"] != in["id"] {
		t.Errorf("adopted desire: %v", de)
	}
	if fs, _ := a.json["findings"].([]any); len(fs) != 1 || fs[0].(map[string]any)["code"] != "unserved" || !strings.Contains(fs[0].(map[string]any)["message"].(string), "draft terminus "+tt.str("id")) {
		t.Errorf("adoption findings: %v", a.json["findings"])
	}
	if r := run(t, ws, "", "desire", "adopt", d.str("id"), "--duration", "PT30M"); r.code != 2 || !strings.Contains(errMsg(r), "retired") {
		t.Errorf("adopt twice: %d %s", r.code, errMsg(r))
	}
	if r := run(t, ws, "", "desire", "edit", d.str("id"), "--title", "x"); r.code != 2 {
		t.Errorf("edit retired desire: %d", r.code)
	}
	// A why and no when: adopted into an intention unresolved reports as incomplete.
	why := mustOK(t, run(t, ws, "", "desire", "add", "--title", "sort the filing", "--serves", tt.str("id")+":for-the-sake-of"), "desire with a why")
	a2 := mustOK(t, run(t, ws, "", "desire", "adopt", why.str("id")), "adopt with a why")
	u := run(t, ws, "", "unresolved")
	found := false
	for _, x := range u.json["entries"].([]any) {
		if x.(map[string]any)["id"] == a2.json["intention"].(map[string]any)["id"] && x.(map[string]any)["status"] == "incomplete" {
			found = true
		}
	}
	if !found {
		t.Errorf("adopted intention with no when not incomplete: %v", u.json)
	}
	// Retire and list.
	mustOK(t, run(t, ws, "", "desire", "retire", bare.str("id"), "--kind", "abandoned", "--reason", "not really"), "abandon")
	l := mustOK(t, run(t, ws, "", "desire", "list"), "list")
	lr := mustOK(t, run(t, ws, "", "desire", "list", "--retired"), "list retired")
	if int(l.json["count"].(float64)) != 0 || int(lr.json["count"].(float64)) != 3 {
		t.Errorf("list: active %v retired %v", l.json["count"], lr.json["count"])
	}
	body := readFile(t, ws, "desires/"+bare.str("id")+".yaml")
	if !strings.HasPrefix(body, "id: "+bare.str("id")+"\nversion: sha256:") || !strings.Contains(body, "retired:\n  kind: abandoned\n  reason: not really\n") {
		t.Errorf("retired file:\n%s", body)
	}
	if v := run(t, ws, "", "validate"); v.code != 0 {
		t.Errorf("validate at the end: %v", v.json["findings"])
	}
	// The index carries the type.
	if idx := readFile(t, ws, "index.yaml"); !strings.Contains(idx, "type: desire") || !strings.Contains(idx, "retired: adopted") {
		t.Errorf("index:\n%s", idx)
	}
}

// --- format-version-0-2 ------------------------------------------------------

func TestMigrateToZeroTwo(t *testing.T) {
	ws := initWS(t) // intentions/0.1
	tt := addIntention(t, ws, "--title", "being someone who follows through")
	mustOK(t, run(t, ws, "", "intention", "firm", tt.str("id")), "firm terminus")
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", ada, "--title", "Weekdays", "--duration", "PT8H", "--calendar", "2026-09/2026-12", "--clock", "09:00/17:00", "--conditional", "deep-work", "--cadence", "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"), "availability")
	avl := mustOK(t, run(t, ws, "", "availability", "list"), "list")
	avlID := avl.json["availability"].([]any)[0].(map[string]any)["id"].(string)
	if f := readFile(t, ws, "availability/"+avlID+".yaml"); !strings.Contains(f, "\nduration: PT8H\n") || !strings.Contains(f, "\nconditional:\n") {
		t.Fatalf("0.1 spelling expected:\n%s", f)
	}
	// A resolution-born commitment: an intention with an untracked party.
	a := addIntention(t, ws, "--title", "Plan with Priya", "--duration", "PT1H", "--calendar", "2026-W38", "--activity", "deep-work", "--party", "https://example.com/people/priya", "--serves", tt.str("id")+":for-the-sake-of")
	sa := mustOK(t, run(t, ws, "", "select", a.str("id"), "--candidate", "1", "--now", rnow), "select a")
	cmt := sa.json["commitment"].(map[string]any)
	cmtID := cmt["id"].(string)
	if f := readFile(t, ws, "commitments/"+cmtID+".yaml"); !strings.Contains(f, "\norigin:\n  resolution: res_") {
		t.Fatalf("0.1 origin shape expected:\n%s", f)
	}
	// A clash the person acknowledges against that commitment.
	b := addIntention(t, ws, "--title", "Same hour", "--duration", "PT1H", "--calendar", "2026-W38", "--clock", "09:00/10:00", "--activity", "deep-work", "--serves", tt.str("id")+":for-the-sake-of")
	mustOK(t, run(t, ws, "", "select", b.str("id"), "--candidate", "1", "--now", rnow), "select b")
	ack := mustOK(t, run(t, ws, "", "acknowledge", b.str("id"), "--kind", "window-clash", "--counterpart", cmtID, "--reason", "fine", "--now", rnow), "acknowledge")
	oldCV := ack.json["acknowledgement"].(map[string]any)["counterpart_version"].(string)
	before := mustOK(t, run(t, ws, "", "check", "--now", rnow), "check before")
	// An unserved intention blocks migration by name.
	u := addIntention(t, ws, "--title", "Unserved", "--duration", "PT1H", "--calendar", "2026-W40")
	if r := run(t, ws, "", "migrate", "--check"); r.code != 2 || !strings.Contains(errMsg(r), u.str("id")) {
		t.Fatalf("migrate with unserved: %d %s", r.code, errMsg(r))
	}
	if !strings.Contains(readFile(t, ws, "intentions.yaml"), "format: intentions/0.1") {
		t.Fatal("refused migration touched format")
	}
	mustOK(t, run(t, ws, "", "intention", "edit", u.str("id"), "--serves", tt.str("id")+":for-the-sake-of"), "serve u")
	// Check writes nothing.
	chk := mustOK(t, run(t, ws, "", "migrate", "--check"), "migrate --check")
	if chk.json["applied"] != false || chk.str("format_before") != "intentions/0.1" || int(chk.json["rewritten"].(float64)) < 2 || len(chk.json["acknowledgements"].([]any)) != 1 {
		t.Errorf("check plan: %v", chk.json)
	}
	if f := readFile(t, ws, "commitments/"+cmtID+".yaml"); !strings.Contains(f, "\norigin:\n  resolution: res_") || !strings.Contains(readFile(t, ws, "intentions.yaml"), "intentions/0.1") {
		t.Fatal("--check wrote")
	}
	// Migrate.
	mig := mustOK(t, run(t, ws, "", "migrate"), "migrate")
	if mig.json["applied"] != true {
		t.Fatalf("migrate: %v", mig.json)
	}
	if !strings.Contains(readFile(t, ws, "intentions.yaml"), "format: intentions/0.3") {
		t.Error("format not rewritten")
	}
	if f := readFile(t, ws, monthPath(t, avlID)); !strings.Contains(f, "\ncapacity: PT8H\n") || !strings.Contains(f, "\nactivities:\n") || strings.Contains(f, "conditional") {
		t.Errorf("availability under 0.2:\n%s", f)
	}
	if f := readFile(t, ws, monthPath(t, cmtID)); !strings.Contains(f, "\norigin: resolution\nresolution: res_") {
		t.Errorf("commitment under 0.2:\n%s", f)
	}
	cv := mustOK(t, run(t, ws, "", "version-of", cmtID), "version-of")
	bs := mustOK(t, run(t, ws, "", "intention", "show", b.str("id")), "show b")
	acks := bs.obj()["acknowledgements"].([]any)
	if got := acks[0].(map[string]any)["counterpart_version"]; got != cv.str("version") || got == oldCV {
		t.Errorf("acknowledgement not carried: %v (old %s, new %s)", got, oldCV, cv.str("version"))
	}
	after := mustOK(t, run(t, ws, "", "check", "--now", rnow), "check after")
	if after.json["count"] != before.json["count"] {
		t.Errorf("check moved across migration: %v -> %v", before.json["count"], after.json["count"])
	}
	if v := run(t, ws, "", "validate"); v.code != 0 || int(v.json["counts"].(map[string]any)["error"].(float64)) != 0 {
		t.Errorf("validate after migrate: %v", v.json["findings"])
	}
	if r := run(t, ws, "", "index", "--check"); r.code != 0 {
		t.Errorf("index drift after migrate: %s", r.stdout)
	}
	if !strings.Contains(readFile(t, ws, "index.yaml"), "format: intentions/0.3") {
		t.Error("index format not rewritten")
	}
	// Idempotent; writes under 0.2 from now on.
	again := mustOK(t, run(t, ws, "", "migrate"), "migrate again")
	if again.json["applied"] != false {
		t.Errorf("second migrate applied: %v", again.json)
	}
	// Under 0.2 an unserved write is refused.
	if r := run(t, ws, "", "intention", "add", "--title", "Bare", "--duration", "PT1H", "--calendar", "2026-W41"); r.code != 2 || !strings.Contains(errMsg(r), "terminus") {
		t.Errorf("unserved under 0.2: %d %s", r.code, errMsg(r))
	}
}

func TestZeroTwoWorkspace(t *testing.T) {
	ws := initWS02(t)
	if !strings.Contains(readFile(t, ws, "intentions.yaml"), "format: intentions/0.2") || !strings.Contains(readFile(t, ws, "index.yaml"), "format: intentions/0.2") {
		t.Fatal("the workspace is not 0.2")
	}
	v := run(t, "", "", "version")
	if reads, _ := v.json["reads"].([]any); v.str("format") != "intentions/0.3" || len(reads) != 3 {
		t.Errorf("version: %v", v.json)
	}
	// An unserved write is refused; a draft terminus and a served intention are fine.
	if r := run(t, ws, "", "intention", "add", "--title", "Bare", "--duration", "PT1H", "--calendar", "2026-W40"); r.code != 2 || !strings.Contains(errMsg(r), "refused") {
		t.Errorf("unserved refused: %d %s", r.code, errMsg(r))
	}
	if fi, _ := os.ReadDir(filepath.Join(ws, "intentions")); len(fi) != 0 {
		t.Error("refused write left a file")
	}
	tt := addIntention(t, ws, "--title", "being someone who follows through")
	mustOK(t, run(t, ws, "", "intention", "firm", tt.str("id")), "firm")
	addIntention(t, ws, "--title", "A", "--duration", "PT1H", "--calendar", "2026-W40", "--serves", tt.str("id")+":for-the-sake-of")
	// A merged unserved file is an error under 0.2.
	raw := "id: int_01a06d10-4c2e-7a91-b3f0-2d8e1a7c5b44\nsubject: " + ada + "\ntitle: Merged\nduration: PT1H\nwindow:\n  calendar: 2026-W40\nstability: tentative\nserves: []\nsource:\n  author: " + ada + "\ntimestamp: 2026-09-04T09:12:00Z\nacknowledgements: []\n"
	_ = os.WriteFile(filepath.Join(ws, "intentions", "int_01a06d10-4c2e-7a91-b3f0-2d8e1a7c5b44.yaml"), []byte(raw), 0o644)
	if r := run(t, ws, "", "validate"); r.code != 4 {
		t.Errorf("unserved under 0.2 should be an error: %d %v", r.code, r.json["counts"])
	}
	_ = os.Remove(filepath.Join(ws, "intentions", "int_01a06d10-4c2e-7a91-b3f0-2d8e1a7c5b44.yaml"))
	// Availability writes the 0.2 spelling, old flags included.
	av := mustOK(t, run(t, ws, "", "availability", "add", "--subject", ada, "--duration", "PT2H", "--calendar", "2026-W40", "--conditional", "deep-work"), "availability add via aliases")
	if f := readFile(t, ws, av.str("path")); !strings.Contains(f, "\ncapacity: PT2H\n") || !strings.Contains(f, "\nactivities:\n  - deep-work\n") {
		t.Errorf("0.2 spelling:\n%s", f)
	}
	if l := mustOK(t, run(t, ws, "", "availability", "list", "--activities", "deep-work"), "list by activities"); int(l.json["count"].(float64)) != 1 {
		t.Errorf("list --activities: %v", l.json)
	}
	// A newer format is refused by name.
	cfg := readFile(t, ws, "intentions.yaml")
	_ = os.WriteFile(filepath.Join(ws, "intentions.yaml"), []byte(strings.Replace(cfg, "intentions/0.2", "intentions/0.4", 1)), 0o644)
	if r := run(t, ws, "", "validate"); r.code != 2 || !strings.Contains(errMsg(r), "intentions/0.4") || !strings.Contains(errMsg(r), "intentions/0.1") {
		t.Errorf("newer format: %d %s", r.code, errMsg(r))
	}
}

func TestTimestampIsLastWrite(t *testing.T) {
	ws := initWS(t)
	tt := addIntention(t, ws, "--title", "being someone who follows through")
	mustOK(t, run(t, ws, "", "intention", "firm", tt.str("id"), "--now", "2026-09-11T00:00:00Z"), "firm")
	if !strings.Contains(readFile(t, ws, tt.str("path")), "timestamp: 2026-09-11T00:00:00Z") {
		t.Error("firm did not move the timestamp")
	}
	a := addIntention(t, ws, "--title", "A", "--duration", "PT1H", "--calendar", "2026-W40", "--serves", tt.str("id")+":for-the-sake-of")
	e := mustOK(t, run(t, ws, "", "intention", "edit", a.str("id"), "--description", "later", "--now", "2026-09-12T00:00:00Z"), "prose edit")
	if !strings.Contains(readFile(t, ws, a.str("path")), "timestamp: 2026-09-12T00:00:00Z") || e.json["projection_changed"] != false {
		t.Errorf("edit: timestamp or version wrong: %v", e.json)
	}
	e = mustOK(t, run(t, ws, "", "intention", "edit", a.str("id"), "--title", "A2", "--timestamp", "2026-09-13T00:00:00Z"), "explicit timestamp")
	if !strings.Contains(readFile(t, ws, a.str("path")), "timestamp: 2026-09-13T00:00:00Z") {
		t.Error("--timestamp not honoured on edit")
	}
	mustOK(t, run(t, ws, "", "intention", "retire", a.str("id"), "--kind", "abandoned", "--now", "2026-09-14T00:00:00Z"), "retire")
	if f := readFile(t, ws, a.str("path")); !strings.Contains(f, "\ntimestamp: 2026-09-14T00:00:00Z\n") {
		t.Errorf("retire did not move the timestamp:\n%s", f)
	}
	// A desire carries parties onto the intention it becomes.
	d := mustOK(t, run(t, ws, "", "desire", "add", "--title", "lunch with Priya", "--party", "https://example.com/people/priya"), "desire with party")
	ad := mustOK(t, run(t, ws, "", "desire", "adopt", d.str("id"), "--duration", "PT1H", "--calendar", "2026-W41"), "adopt")
	if ps, _ := ad.json["intention"].(map[string]any)["object"].(map[string]any)["parties"].([]any); len(ps) != 1 || ps[0] != "https://example.com/people/priya" {
		t.Errorf("parties not carried: %v", ad.json["intention"])
	}
	if v := run(t, ws, "", "validate"); v.code != 0 {
		t.Errorf("validate: %v", v.json["findings"])
	}
}

func TestTerminusRetirement(t *testing.T) {
	retire := func(ws, id string, args ...string) result {
		return run(t, ws, "", append([]string{"intention", "retire", id}, args...)...)
	}
	firmTerminus := func(ws, title string) string {
		id := addIntention(t, ws, "--title", title).str("id")
		mustOK(t, run(t, ws, "", "intention", "firm", id), "firm "+title)
		return id
	}
	ws := initWS(t)
	tt := firmTerminus(ws, "being someone who follows through")
	u := firmTerminus(ws, "being someone who keeps their word")
	sched := addIntention(t, ws, "--title", "Plan", "--duration", "PT1H", "--serves", u+":for-the-sake-of").str("id")
	a := addIntention(t, ws, "--title", "A", "--duration", "PT1H", "--serves", tt+":for-the-sake-of").str("id")
	b := addIntention(t, ws, "--title", "B", "--duration", "PT1H", "--serves", a+":in-order-to").str("id")

	if r := retire(ws, tt, "--kind", "fulfilled"); r.code != 2 || !strings.Contains(errMsg(r), "abandoned") {
		t.Errorf("fulfilled terminus: %d %s", r.code, errMsg(r))
	}
	if r := retire(ws, tt, "--kind", "superseded", "--superseded-by", sched); r.code != 2 || !strings.Contains(errMsg(r), "not a terminus") {
		t.Errorf("scheduled successor: %d %s", r.code, errMsg(r))
	}
	// Sole ground of A, and through it B: refused, naming both and the ways out.
	// This workspace is 0.1; the refusal holds under either version.
	r := retire(ws, tt, "--kind", "abandoned")
	if r.code != 2 || !strings.Contains(errMsg(r), a+", "+b) || !strings.Contains(errMsg(r), "intentions intention edit "+tt+" --stability tentative") || !strings.Contains(errMsg(r), "one or more termini of the subject, at least one of them firm, such as "+u) {
		t.Errorf("sole ground: %d %s %v", r.code, errMsg(r), r.json)
	}
	if strings.Contains(readFile(t, ws, "intentions/"+tt+".yaml"), "retired:") {
		t.Error("file changed after refusal")
	}
	// A harness never retires a firm terminus, nor the person's draft; it may withdraw its own.
	if r := retire(ws, u, "--kind", "abandoned", "--harness", "claude"); r.code != 2 || !strings.Contains(errMsg(r), "person's act") {
		t.Errorf("harness firm: %d %s", r.code, errMsg(r))
	}
	draft := addIntention(t, ws, "--title", "being someone who rests").str("id")
	if r := retire(ws, draft, "--kind", "abandoned", "--harness", "claude"); r.code != 2 {
		t.Errorf("harness retires the person's draft: %d %s", r.code, errMsg(r))
	}
	own := addIntention(t, ws, "--title", "being someone who reads", "--harness", "claude").str("id")
	mustOK(t, retire(ws, own, "--kind", "abandoned", "--harness", "claude"), "harness withdraws its own draft")
	// Superseded by a draft leaves A unserved; by a firm terminus passes the ground on.
	if r := retire(ws, tt, "--kind", "superseded", "--superseded-by", draft); r.code != 2 || !strings.Contains(errMsg(r), a) {
		t.Errorf("superseded by a draft: %d %s", r.code, errMsg(r))
	}
	mustOK(t, retire(ws, tt, "--kind", "superseded", "--superseded-by", u), "superseded by a firm terminus")
	v := run(t, ws, "", "validate")
	if v.code != 0 || strings.Contains(v.stdout, a) {
		t.Errorf("A served through the successor: %d %s", v.code, v.stdout)
	}
	// An add serving the superseded reason carries no findings.
	if r := addIntention(t, ws, "--title", "C", "--duration", "PT1H", "--serves", tt+":for-the-sake-of"); r.json["findings"] != nil {
		t.Errorf("add through a superseded reason: %v", r.json["findings"])
	}
	// u now grounds the plan, A, B and C; with another firm ground beside it, nothing blocks.
	w := firmTerminus(ws, "being someone who shows up")
	mustOK(t, run(t, ws, "", "intention", "edit", a, "--serves", w+":for-the-sake-of", "--serves", tt+":for-the-sake-of"), "second ground")
	if r := retire(ws, u, "--kind", "abandoned"); r.code != 2 || strings.Contains(errMsg(r), a) || !strings.Contains(errMsg(r), sched) {
		t.Errorf("another ground spares A only: %d %s", r.code, errMsg(r))
	}
	// Nothing rests on it.
	lone := firmTerminus(ws, "being someone who sings")
	mustOK(t, retire(ws, lone, "--kind", "abandoned"), "nothing rests on it")
}

func TestTerminusWithdrawalUnder02(t *testing.T) {
	ws := initWS02(t)
	tt := addIntention(t, ws, "--title", "being someone who follows through").str("id")
	mustOK(t, run(t, ws, "", "intention", "firm", tt), "firm")
	a := addIntention(t, ws, "--title", "A", "--duration", "PT1H", "--serves", tt+":for-the-sake-of").str("id")
	// Withdrawal is accepted; validate then reports A unserved at error level.
	mustOK(t, run(t, ws, "", "intention", "edit", tt, "--stability", "tentative"), "withdraw")
	v := run(t, ws, "", "validate")
	if v.code != 4 || !strings.Contains(v.stdout, a) || !strings.Contains(v.stdout, "unserved") {
		t.Errorf("withdrawal: %d %s", v.code, v.stdout)
	}
}

func TestMigrateCountsASupersededReasonAsGround(t *testing.T) {
	ws := initWS(t) // intentions/0.1
	tt := addIntention(t, ws, "--title", "being someone who follows through").str("id")
	u := addIntention(t, ws, "--title", "being someone who keeps their word").str("id")
	mustOK(t, run(t, ws, "", "intention", "firm", tt), "firm t")
	mustOK(t, run(t, ws, "", "intention", "firm", u), "firm u")
	a := addIntention(t, ws, "--title", "A", "--duration", "PT1H", "--serves", tt+":for-the-sake-of").str("id")
	mustOK(t, run(t, ws, "", "intention", "retire", tt, "--kind", "superseded", "--superseded-by", u), "supersede")
	if r := run(t, ws, "", "migrate", "--check"); r.code != 0 {
		t.Errorf("A is served through the successor, yet migrate refuses: %d %s (%s)", r.code, errMsg(r), a)
	}
}

func TestHabit(t *testing.T) {
	ws := initWS02(t)
	tt := addIntention(t, ws, "--title", "being someone who writes").str("id")
	mustOK(t, run(t, ws, "", "intention", "firm", tt), "firm terminus")
	pol := addIntention(t, ws, "--title", "Small things may be firmed", "--auto-firm", "max_duration=PT30M").str("id")
	mustOK(t, run(t, ws, "", "intention", "firm", pol), "firm policy")
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", ada, "--capacity", "PT3H", "--calendar", "2026-09/2026-12", "--clock", "09:00/12:00", "--cadence", "FREQ=WEEKLY;BYDAY=TU"), "supply")
	rec := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "Pages", "--duration", "PT1H", "--calendar", "2026-09/2026-12", "--cadence", "FREQ=WEEKLY;BYDAY=TU", "--serves", tt+":for-the-sake-of"), "recurring").str("id")
	g := mustOK(t, run(t, ws, "", "generate", "--horizon", "P2W", "--now", rnow), "generate")
	created := g.json["created"].([]any)
	if len(created) != 2 {
		t.Fatalf("generate: %v", g.json)
	}
	first := created[0].(map[string]any)["id"].(string)
	second := created[1].(map[string]any)["id"].(string)
	mustOK(t, run(t, ws, "", "select", first, "--candidate", "1", "--now", rnow), "place the first instance")
	files := map[string]string{first: readFile(t, ws, "intentions/"+first+".yaml"), second: readFile(t, ws, "intentions/"+second+".yaml")}

	// A harness never sets habit, policy or not; a one-off never carries it.
	for _, extra := range [][]string{nil, {"--policy", pol}} {
		r := run(t, ws, "", append([]string{"intention", "edit", rec, "--habit", "--harness", "claude"}, extra...)...)
		if r.code != 2 || !strings.Contains(errMsg(r), "person's act") {
			t.Errorf("harness habituates %v: %d %s", extra, r.code, errMsg(r))
		}
	}
	if r := run(t, ws, "", "intention", "add", "--title", "Once", "--duration", "PT1H", "--calendar", "2026-W40", "--serves", tt+":for-the-sake-of", "--habit"); r.code != 2 || !strings.Contains(errMsg(r), "cadence") {
		t.Errorf("habit on a one-off: %d %s", r.code, errMsg(r))
	}
	// The person habituates: the version moves and no instance changes.
	before := readFile(t, ws, "intentions/"+rec+".yaml")
	h := mustOK(t, run(t, ws, "", "intention", "edit", rec, "--habit"), "person habituates")
	body := readFile(t, ws, "intentions/"+rec+".yaml")
	if !strings.Contains(body, "\ncadence: FREQ=WEEKLY;BYDAY=TU\nhabit: true\n") || h.str("previous_version") == h.str("version") || body == before {
		t.Errorf("habituated file:\n%s", body)
	}
	for id, was := range files {
		if readFile(t, ws, "intentions/"+id+".yaml") != was {
			t.Errorf("habituation touched instance %s", id)
		}
	}
	// No plan: generate skips it, silently unless named; the dormant instance asks nothing and is refused.
	g = mustOK(t, run(t, ws, "", "generate", "--horizon", "P4W", "--now", rnow), "generate a habit")
	if len(g.json["created"].([]any)) != 0 || len(g.json["skipped"].([]any)) != 0 {
		t.Errorf("unnamed habit: %v", g.json)
	}
	g = mustOK(t, run(t, ws, "", "generate", "--horizon", "P4W", "--recurring", rec, "--now", rnow), "generate the named habit")
	if sk := g.json["skipped"].([]any); len(sk) != 1 || !strings.Contains(sk[0].(map[string]any)["reason"].(string), "habit") {
		t.Errorf("named habit: %v", g.json)
	}
	for _, verb := range [][]string{{"resolve", second}, {"select", second, "--candidate", "1"}} {
		r := run(t, ws, "", append(verb, "--now", rnow)...)
		if r.code != 2 || !strings.Contains(errMsg(r), "held as habit") || !strings.Contains(errMsg(r), "--clear-habit") {
			t.Errorf("%s a dormant instance: %d %s", verb[0], r.code, errMsg(r))
		}
	}
	u := mustOK(t, run(t, ws, "", "unresolved", "--now", rnow), "unresolved")
	for _, e := range u.json["entries"].([]any) {
		if id := e.(map[string]any)["id"]; id == second || id == first {
			t.Errorf("unresolved lists a habit's instance: %v", e)
		}
	}
	mustOK(t, run(t, ws, "", "select", first, "--replace", "--candidate", "1", "--now", rnow), "a placed instance re-resolves as before")
	// A harness may edit a habit and may revert it; clearing cadence first is refused.
	mustOK(t, run(t, ws, "", "intention", "edit", rec, "--description", "after coffee", "--harness", "claude"), "harness edits a habit")
	if !strings.Contains(readFile(t, ws, "intentions/"+rec+".yaml"), "\nhabit: true\n") {
		t.Error("a harness edit dropped habit")
	}
	if r := run(t, ws, "", "intention", "edit", rec, "--clear-cadence"); r.code != 2 || !strings.Contains(errMsg(r), "--clear-habit") {
		t.Errorf("clear cadence on a habit: %d %s", r.code, errMsg(r))
	}
	mustOK(t, run(t, ws, "", "intention", "edit", rec, "--clear-habit", "--harness", "claude"), "harness reverts")
	if strings.Contains(readFile(t, ws, "intentions/"+rec+".yaml"), "habit") {
		t.Error("revert left habit")
	}
	if r := mustOK(t, run(t, ws, "", "resolve", second, "--now", rnow), "resolve after revert"); r.code != 0 {
		t.Error("instance still dormant")
	}
	if g = mustOK(t, run(t, ws, "", "generate", "--horizon", "P4W", "--now", rnow), "generate resumes"); len(g.json["created"].([]any)) == 0 {
		t.Errorf("generate did not resume: %v", g.json)
	}
}

func TestHabitUnder01(t *testing.T) {
	ws := initWS(t) // intentions/0.1
	tt := addIntention(t, ws, "--title", "being someone who writes").str("id")
	mustOK(t, run(t, ws, "", "intention", "firm", tt), "firm")
	rec := addIntention(t, ws, "--title", "Pages", "--duration", "PT1H", "--calendar", "2026-09/2026-12", "--cadence", "FREQ=WEEKLY;BYDAY=TU", "--serves", tt+":for-the-sake-of").str("id")
	if r := run(t, ws, "", "intention", "edit", rec, "--habit"); r.code != 2 || !strings.Contains(errMsg(r), "intentions migrate") {
		t.Errorf("habit under 0.1: %d %s", r.code, errMsg(r))
	}
	// A habit merged into a 0.1 file has no effect until migrate.
	path := filepath.Join(ws, "intentions", rec+".yaml")
	b := readFileAt(t, path)
	if err := os.WriteFile(path, []byte(strings.Replace(b, "\ncadence: FREQ=WEEKLY;BYDAY=TU\n", "\ncadence: FREQ=WEEKLY;BYDAY=TU\nhabit: true\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	g := mustOK(t, run(t, ws, "", "generate", "--horizon", "P2W", "--now", rnow), "generate under 0.1")
	if len(g.json["created"].([]any)) != 2 {
		t.Errorf("a merged habit under 0.1 should still generate: %v", g.json)
	}
	u := mustOK(t, run(t, ws, "", "unresolved", "--now", rnow), "unresolved under 0.1")
	if int(u.json["count"].(float64)) != 2 {
		t.Errorf("instances under 0.1 should be listed: %v", u.json["counts"])
	}
}

func TestMigrateBringsAMergedHabitIntoEffect(t *testing.T) {
	ws := initWS(t) // intentions/0.1
	tt := addIntention(t, ws, "--title", "being someone who writes").str("id")
	mustOK(t, run(t, ws, "", "intention", "firm", tt), "firm")
	rec := addIntention(t, ws, "--title", "Pages", "--duration", "PT1H", "--calendar", "2026-09/2026-12", "--cadence", "FREQ=WEEKLY;BYDAY=TU", "--serves", tt+":for-the-sake-of")
	path := filepath.Join(ws, "intentions", rec.str("id")+".yaml")
	b := readFileAt(t, path)
	if err := os.WriteFile(path, []byte(strings.Replace(b, "\ncadence: FREQ=WEEKLY;BYDAY=TU\n", "\ncadence: FREQ=WEEKLY;BYDAY=TU\nhabit: true\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if v := run(t, ws, "", "validate"); v.code != 4 {
		t.Errorf("habit under 0.1 should fail validate: %d", v.code)
	}
	mustOK(t, run(t, ws, "", "migrate"), "migrate")
	after := readFile(t, ws, monthPath(t, rec.str("id")))
	if !strings.Contains(after, "\nhabit: true\n") || strings.Contains(after, "version: "+rec.str("version")+"\n") {
		t.Errorf("migrated habit should keep the field and move its version:\n%s", after)
	}
	mustOK(t, run(t, ws, "", "validate"), "validate after migrate")
	o := mustOK(t, run(t, ws, "", "occurrences", "--recurring", rec.str("id"), "--now", rnow), "occurrences")
	if o.json["count"] != 0.0 || !strings.Contains(o.stdout, "held as habit") {
		t.Errorf("a migrated habit has occurrences: %v", o.json)
	}
}

func TestCalendarHold(t *testing.T) {
	ws := initWS02(t)
	tt := addIntention(t, ws, "--title", "being someone who writes").str("id")
	mustOK(t, run(t, ws, "", "intention", "firm", tt), "firm terminus")
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", ada, "--capacity", "PT3H", "--calendar", "2026-09/2026-12", "--clock", "09:00/12:00", "--cadence", "FREQ=WEEKLY;BYDAY=TU"), "supply")
	place := func(title string) string {
		id := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", title, "--duration", "PT1H", "--calendar", "2026-09/2026-12", "--serves", tt+":for-the-sake-of"), "add "+title).str("id")
		mustOK(t, run(t, ws, "", "select", id, "--candidate", "1", "--now", rnow), "place "+title)
		return id
	}
	a, b := place("Draft chapter"), place("Revise chapter")
	mustOK(t, run(t, ws, "", "intention", "firm", a), "the person firms a")
	unplaced := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "Someday", "--duration", "PT1H", "--calendar", "2026-09/2026-12", "--serves", tt+":for-the-sake-of"), "unplaced").str("id")

	// A harness records its hold on a firm intention: no policy, nothing else moves.
	path := "intentions/" + a + ".yaml"
	before := readFile(t, ws, path)
	r := mustOK(t, run(t, ws, "", "intention", "edit", a, "--external", "icalendar:abc-123@cal.example", "--harness", "claude"), "harness records a hold")
	body := readFile(t, ws, path)
	if r.str("previous_version") != r.str("version") || !strings.Contains(body, "\nexternal:\n  system: icalendar\n  uid: abc-123@cal.example\n") {
		t.Errorf("hold recorded:\n%s", body)
	}
	if strings.Index(body, "\nplacement:") > strings.Index(body, "\nexternal:") {
		t.Errorf("external not after placement:\n%s", body)
	}
	if !strings.Contains(body, "stability: firm") || strings.Contains(body, "harness:") || strings.Contains(before, "harness:") {
		t.Errorf("the hold write restamped the source or stability:\n%s", body)
	}
	if v := mustOK(t, run(t, ws, "", "validate"), "validate"); int(v.json["counts"].(map[string]any)["error"].(float64)) != 0 {
		t.Errorf("validate after a hold: %v", v.json)
	}
	if show := text(t, ws, "intention", "show", a); !strings.Contains(show.stdout, "uid: abc-123@cal.example") {
		t.Errorf("show:\n%s", show.stdout)
	}

	// The value's form, and the rules.
	refused := func(what, says string, args ...string) {
		t.Helper()
		if r := run(t, ws, "", append([]string{"intention", "edit"}, args...)...); r.code != 2 || !strings.Contains(errMsg(r), says) {
			t.Errorf("%s: %d %s", what, r.code, errMsg(r))
		}
	}
	refused("with parties", "belongs on that commitment", b, "--external", "icalendar:p", "--party", room)
	mustOK(t, run(t, ws, "", "intention", "edit", b, "--external", "jscalendar:urn:uuid:42"), "uid with colons")
	if body := readFile(t, ws, "intentions/"+b+".yaml"); !strings.Contains(body, "system: jscalendar\n  uid: urn:uuid:42\n") {
		t.Errorf("split on the first colon:\n%s", body)
	}
	for _, bad := range []string{"abc-123", ":abc", "icalendar:"} {
		if r := run(t, ws, "", "intention", "edit", b, "--external", bad); r.code != 2 || !strings.Contains(errMsg(r), "<system>:<uid>") {
			t.Errorf("--external %q: %d %s", bad, r.code, errMsg(r))
		}
	}
	if r := run(t, ws, "", "intention", "edit", b, "--external", "outlook:x"); r.code != 2 || !strings.Contains(errMsg(r), "external.system") {
		t.Errorf("unknown system: %d %s", r.code, errMsg(r))
	}
	refused("unplaced", "has none", unplaced, "--external", "icalendar:u")
	refused("gaining parties", "clear it in the same write", a, "--party", room)
	refused("duplicate", "already the hold of "+a, b, "--external", "icalendar:abc-123@cal.example")
	if r := run(t, ws, "", "intention", "add", "--title", "x", "--external", "icalendar:y"); r.code != 2 {
		t.Errorf("add takes --external: %d", r.code)
	}

	// Replacement keeps the link; retirement keeps it; the lookup finds a retired holder.
	mustOK(t, run(t, ws, "", "select", a, "--candidate", "2", "--replace", "--now", rnow), "replace")
	if !strings.Contains(readFile(t, ws, path), "uid: abc-123@cal.example") {
		t.Error("replacement dropped the hold")
	}
	mustOK(t, run(t, ws, "", "intention", "retire", a, "--kind", "fulfilled"), "retire")
	if !strings.Contains(readFile(t, ws, path), "uid: abc-123@cal.example") {
		t.Error("retirement dropped the hold")
	}
	refused("duplicate of a retired holder", "already the hold of "+a, b, "--external", "icalendar:abc-123@cal.example")
	l := mustOK(t, run(t, ws, "", "intention", "list", "--external", "abc-123@cal.example"), "lookup")
	if l.json["count"].(float64) != 1 || l.json["intentions"].([]any)[0].(map[string]any)["id"] != a {
		t.Errorf("lookup of a retired holder: %v", l.json)
	}
	if l := mustOK(t, run(t, ws, "", "intention", "list", "--external", "abc-123@cal.example", "--external-system", "jscalendar"), "lookup by system"); l.json["count"].(float64) != 0 {
		t.Errorf("system narrows: %v", l.json)
	}
	if l := mustOK(t, run(t, ws, "", "intention", "list", "--external", "not-a-hold"), "no hold"); l.json["count"].(float64) != 0 {
		t.Errorf("unknown uid: %v", l.json)
	}
	if r := run(t, ws, "", "intention", "list", "--external-system", "icalendar"); r.code != 2 {
		t.Errorf("--external-system alone: %d", r.code)
	}

	// Clearing, by a harness, leaves the version; clearing lets parties in.
	c := mustOK(t, run(t, ws, "", "intention", "edit", b, "--clear-external", "--harness", "claude"), "harness clears")
	if c.str("previous_version") != c.str("version") || strings.Contains(readFile(t, ws, "intentions/"+b+".yaml"), "external") {
		t.Errorf("clear: %v", c.json)
	}
	mustOK(t, run(t, ws, "", "intention", "edit", b, "--external", "icalendar:q"), "hold again")
	mustOK(t, run(t, ws, "", "intention", "edit", b, "--party", room, "--clear-external"), "gain parties and drop the hold in one write")
}

// TestHoldImportedBeforeRecognised covers recording a hold link that an
// imported commitment already carries: accepted, with the warning in the
// result, until the commitment is cancelled.
func TestHoldImportedBeforeRecognised(t *testing.T) {
	ws := initWS02(t)
	tt := addIntention(t, ws, "--title", "being someone who writes").str("id")
	mustOK(t, run(t, ws, "", "intention", "firm", tt), "firm terminus")
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", ada, "--capacity", "PT3H", "--calendar", "2026-09/2026-12", "--clock", "09:00/12:00", "--cadence", "FREQ=WEEKLY;BYDAY=TU"), "supply")
	a := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "Draft chapter", "--duration", "PT1H", "--calendar", "2026-09/2026-12", "--serves", tt+":for-the-sake-of"), "add").str("id")
	mustOK(t, run(t, ws, "", "select", a, "--candidate", "1", "--now", rnow), "place")
	cmt := writeImport(t, ws, "cmt_01a06d15-3f8a-7d61-8c2b-9a4e6f1d3b05", "2026-09-15T09:00:00+10:00", "PT1H", "accepted",
		"external:\n  system: icalendar\n  uid: abc-123@cal.example\n")

	hasWarning := func(r result) bool {
		for _, f := range listOf(r.json["findings"]) {
			m := f.(map[string]any)
			if m["code"] == "hold_imported" && m["severity"] == "warning" && strings.Contains(m["message"].(string), cmt) {
				return true
			}
		}
		return false
	}
	r := mustOK(t, run(t, ws, "", "intention", "edit", a, "--external", "icalendar:abc-123@cal.example", "--harness", "claude"), "record the link")
	if !hasWarning(r) {
		t.Errorf("the write carries no hold_imported: %v", r.json)
	}
	if !strings.Contains(readFile(t, ws, "intentions/"+a+".yaml"), "uid: abc-123@cal.example") {
		t.Error("the write was not applied")
	}
	if v := mustOK(t, run(t, ws, "", "validate"), "validate"); v.json["ok"] != true || int(v.json["counts"].(map[string]any)["warning"].(float64)) < 1 {
		t.Errorf("validate: %v", v.json)
	}
	if tx := text(t, ws, "intention", "edit", a, "--description", "touched"); tx.code != 0 || !strings.Contains(tx.stdout, "warning hold_imported") {
		t.Errorf("text output: %d\n%s", tx.code, tx.stdout)
	}

	mustOK(t, run(t, ws, "", "commitment", "cancel", cmt, "--now", rnow), "cancel the imported hold")
	if r := mustOK(t, run(t, ws, "", "intention", "edit", a, "--description", "again"), "edit after cancel"); hasWarning(r) {
		t.Errorf("warning after cancel: %v", r.json)
	}
}

func listOf(v any) []any { l, _ := v.([]any); return l }

func codesIn(r result) map[string]int {
	got := map[string]int{}
	for _, f := range listOf(r.json["findings"]) {
		got[f.(map[string]any)["code"].(string)]++
	}
	return got
}

// TestImportAndAdopt covers a concert ticket imported, adopted for the
// intention it is the occasion of, moved, re-adopted, released by a
// replacing selection, and cancelled.
func TestImportAndAdopt(t *testing.T) {
	ws := initWS02(t)
	tt := addIntention(t, ws, "--title", "being someone who hears live music").str("id")
	mustOK(t, run(t, ws, "", "intention", "firm", tt), "firm terminus")
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", ada, "--capacity", "PT6H", "--calendar", "2026-09/2026-12", "--clock", "18:00/23:00"), "evenings")
	concert := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "See the quartet", "--duration", "PT2H", "--calendar", "2026-09/2026-12", "--serves", tt+":for-the-sake-of"), "intention").str("id")

	ticket := `{"system":"icalendar","uid":"ticket-1@venue.example","start":"2026-09-18T19:00:00+10:00","duration":"PT2H","title":"Quartet"}`
	imp := mustOK(t, run(t, ws, ticket, "commitment", "import", "--event", "-", "--now", rnow), "import")
	cmt := imp.str("id")
	if imp.str("outcome") != "created" || codesIn(imp)["directed_at_no_one"] != 1 {
		t.Fatalf("import: %v", imp.json)
	}
	if body := readFile(t, ws, "commitments/"+cmt+".yaml"); !strings.Contains(body, "uri: "+ada+"\n    status: accepted") || !strings.Contains(body, "origin: import") {
		t.Errorf("ticket parties:\n%s", body)
	}
	v := mustOK(t, run(t, ws, "", "validate"), "validate")
	if c := codesIn(v); c["directed_at_no_one"] != 1 || c["calendar_addresses_missing"] != 1 {
		t.Errorf("validate before adopting: %v", c)
	}
	if again := mustOK(t, run(t, ws, ticket, "commitment", "import", "--event", "-", "--now", rnow), "re-import"); again.str("outcome") != "unchanged" {
		t.Errorf("re-import: %v", again.json)
	}

	// Refusals.
	refused := func(what, says string, args ...string) {
		t.Helper()
		if r := run(t, ws, "", append([]string{"commitment", "adopt"}, args...)...); r.code != 2 || !strings.Contains(errMsg(r), says) {
			t.Errorf("%s: %d %s", what, r.code, errMsg(r))
		}
	}
	withParties := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "Dinner", "--duration", "PT2H", "--calendar", "2026-09/2026-12", "--party", room, "--serves", tt+":for-the-sake-of"), "with parties").str("id")
	refused("with parties", "gets its commitment by resolution", cmt, withParties)
	held := mustOK(t, run(t, ws, "", "intention", "add", "--now", rnow, "--title", "Practice", "--duration", "PT1H", "--calendar", "2026-09/2026-12", "--serves", tt+":for-the-sake-of"), "held").str("id")
	mustOK(t, run(t, ws, "", "select", held, "--candidate", "1", "--now", rnow), "place held")
	mustOK(t, run(t, ws, "", "intention", "edit", held, "--external", "icalendar:hold-9"), "hold")
	refused("with a hold", "--clear-external", cmt, held)

	// Adopt: a person's selection, one occupation.
	ad := mustOK(t, run(t, ws, "", "commitment", "adopt", cmt, concert, "--now", rnow), "adopt")
	rec := ad.json["resolution"].(map[string]any)
	if rec["selector"] != "person" || rec["candidates_considered"].(float64) != 1 || ad.str("adopted") != cmt {
		t.Errorf("adopt record: %v", ad.json)
	}
	for _, d := range listOf(rec["displaced"]) {
		if d == cmt {
			t.Error("displaced names the adopted commitment")
		}
	}
	if body := readFile(t, ws, "commitments/"+cmt+".yaml"); !strings.Contains(body, "intention: "+concert) || !strings.Contains(body, "origin: import") || strings.Contains(body, "resolution:") {
		t.Errorf("adopted commitment:\n%s", body)
	}
	if body := readFile(t, ws, "intentions/"+concert+".yaml"); !strings.Contains(body, "start: 2026-09-18T19:00:00+10:00") {
		t.Errorf("intention placement:\n%s", body)
	}
	chk := mustOK(t, run(t, ws, "", "check", "--now", rnow), "check")
	for _, f := range listOf(chk.json["flags"]) {
		m := f.(map[string]any)
		if m["kind"] == "window-clash" && (m["subject"] == cmt && m["counterpart"] == concert || m["subject"] == concert && m["counterpart"] == cmt) {
			t.Errorf("the pair clashes: %v", m)
		}
	}
	if c := codesIn(mustOK(t, run(t, ws, "", "validate"), "validate adopted")); c["directed_at_no_one"] != 0 || c["adopted_moved"] != 0 {
		t.Errorf("validate after adopting: %v", c)
	}
	refused("two commitments", "already the intention of", mustOK(t, run(t, ws, strings.Replace(ticket, "ticket-1", "ticket-2", 1), "commitment", "import", "--event", "-", "--now", rnow), "second ticket").str("id"), concert)

	// Edits that would break the adoption are refused.
	if r := run(t, ws, "", "intention", "edit", concert, "--external", "icalendar:x"); r.code != 2 || !strings.Contains(errMsg(r), cmt) {
		t.Errorf("hold on an adopted intention: %d %s", r.code, errMsg(r))
	}
	if r := run(t, ws, "", "intention", "edit", concert, "--party", room); r.code != 2 || !strings.Contains(errMsg(r), "by resolution") {
		t.Errorf("parties on an adopted intention: %d %s", r.code, errMsg(r))
	}

	// The venue moves the show; the import keeps the adoption; adopting again fixes it.
	moved := strings.Replace(ticket, "2026-09-18T19:00", "2026-09-19T19:00", 1)
	if r := mustOK(t, run(t, ws, moved, "commitment", "import", "--event", "-", "--now", rnow), "moved"); r.str("outcome") != "updated" || codesIn(r)["adopted_moved"] != 1 {
		t.Errorf("moved import: %v", r.json)
	}
	if !strings.Contains(readFile(t, ws, "commitments/"+cmt+".yaml"), "intention: "+concert) {
		t.Error("re-import cleared intention")
	}
	if v := mustOK(t, run(t, ws, "", "validate"), "validate moved"); codesIn(v)["adopted_moved"] != 1 || v.json["ok"] != true {
		t.Errorf("validate moved: %v", v.json)
	}
	mustOK(t, run(t, ws, "", "commitment", "adopt", cmt, concert, "--now", rnow), "adopt again without --replace")
	if codesIn(mustOK(t, run(t, ws, "", "validate"), "validate re-adopted"))["adopted_moved"] != 0 {
		t.Error("adopting again left adopted_moved")
	}

	// A replacing selection releases the import instead of cancelling it.
	sel := mustOK(t, run(t, ws, "", "select", concert, "--candidate", "1", "--replace", "--now", rnow), "replace")
	if um, ok := sel.json["unlinked_commitment"].(map[string]any); !ok || um["id"] != cmt {
		t.Errorf("replace: %v", sel.json)
	}
	body := readFile(t, ws, "commitments/"+cmt+".yaml")
	if strings.Contains(body, "intention:") || strings.Contains(body, "retired:") {
		t.Errorf("released import:\n%s", body)
	}

	// Adopt with --replace over that selection, then the venue cancels.
	refused("placed without replace", "--replace", cmt, concert)
	mustOK(t, run(t, ws, "", "commitment", "adopt", cmt, concert, "--replace", "--now", rnow), "adopt with --replace")
	mustOK(t, run(t, ws, "", "commitment", "cancel", cmt, "--now", rnow), "venue cancels")
	if strings.Contains(readFile(t, ws, "intentions/"+concert+".yaml"), "placement:") {
		t.Error("cancelling the adopted commitment left the placement")
	}
	refused("retired", "is retired", cmt, concert)
	if r := mustOK(t, run(t, ws, ticket, "commitment", "import", "--event", "-", "--now", rnow), "re-import cancelled"); r.str("outcome") != "retired" {
		t.Errorf("cancelled event came back: %v", r.json)
	}

	// The intention's own hold is recognised.
	if r := mustOK(t, run(t, ws, `{"system":"icalendar","uid":"hold-9","start":"2026-09-18T09:00:00+10:00","duration":"PT1H"}`, "commitment", "import", "--event", "-", "--now", rnow), "own hold"); r.str("outcome") != "recognised" || r.str("intention") != held {
		t.Errorf("hold: %v", r.json)
	}
	if r := run(t, ws, `{"system":"icalendar","uid":"x","start":"2026-09-18","duration":"PT1H"}`, "commitment", "import", "--event", "-"); r.code != 2 {
		t.Errorf("bad event: %d", r.code)
	}
}

// TestPlacementZones covers the zone an import keeps or drops, adoption
// copying it, and validate on hand-edited starts.
func TestPlacementZones(t *testing.T) {
	ws := initWS02(t)
	imp := func(ev, what string) result {
		t.Helper()
		return mustOK(t, run(t, ws, ev, "commitment", "import", "--event", "-", "--now", rnow), what)
	}
	ev := func(uid, start, tz string) string {
		s := `{"system":"icalendar","uid":"` + uid + `","start":"` + start + `","duration":"PT1H"`
		if tz != "" {
			s += `,"time_zone":"` + tz + `"`
		}
		return s + "}"
	}
	startOf := func(r result) string {
		return r.json["object"].(map[string]any)["placement"].(map[string]any)["start"].(string)
	}

	// Kept: the offset as given, the name appended, written plain.
	kept := imp(ev("a@x", "2026-09-18T19:00:00+01:00", "Europe/London"), "kept")
	if startOf(kept) != "2026-09-18T19:00:00+01:00[Europe/London]" || kept.json["zone_dropped"] != nil {
		t.Errorf("kept: %v", kept.json)
	}
	if body := readFile(t, ws, "commitments/"+kept.str("id")+".yaml"); !strings.Contains(body, "\n  start: 2026-09-18T19:00:00+01:00[Europe/London]\n") {
		t.Errorf("kept file:\n%s", body)
	}
	// Dropped: an unknown name is reported, and no suffix is written.
	dropped := imp(ev("b@x", "2026-09-18T19:00:00+10:00", "AUS Eastern Standard Time"), "dropped")
	if startOf(dropped) != "2026-09-18T19:00:00+10:00" || dropped.json["zone_dropped"].(map[string]any)["time_zone"] != "AUS Eastern Standard Time" {
		t.Errorf("dropped: %v", dropped.json)
	}
	// UTC: no suffix, nothing dropped.
	for _, c := range [][2]string{{"2026-09-18T09:00:00Z", "Etc/UTC"}, {"2026-09-18T10:00:00Z", "UTC"}, {"2026-09-18T09:00:00Z", "Europe/London"}} {
		u := imp(ev("u-"+c[1]+c[0]+"@x", c[0], c[1]), "utc")
		if startOf(u) != c[0] || u.json["zone_dropped"] != nil {
			t.Errorf("utc %v: %v", c, u.json)
		}
	}
	// A start already carrying a suffix must agree with time_zone.
	if r := run(t, ws, ev("c@x", "2026-09-18T19:00:00+10:00[Australia/Brisbane]", "Australia/Sydney"), "commitment", "import", "--event", "-", "--now", rnow); r.code != 2 || !strings.Contains(errMsg(r), "same zone") {
		t.Errorf("disagreeing suffix: %d %s", r.code, errMsg(r))
	}
	if r := imp(ev("c@x", "2026-09-18T19:00:00+10:00[Australia/Brisbane]", "Australia/Brisbane"), "agreeing suffix"); startOf(r) != "2026-09-18T19:00:00+10:00[Australia/Brisbane]" {
		t.Errorf("agreeing suffix: %v", r.json)
	}
	// A re-import that only gains a zone is updated, with the version unchanged.
	plain := imp(ev("d@x", "2026-09-18T19:00:00+10:00", ""), "plain")
	gained := imp(ev("d@x", "2026-09-18T19:00:00+10:00", "Australia/Brisbane"), "gained")
	if gained.str("outcome") != "updated" || gained.str("id") != plain.str("id") || gained.str("previous_version") != gained.str("version") || startOf(gained) != "2026-09-18T19:00:00+10:00[Australia/Brisbane]" {
		t.Errorf("gained: %v", gained.json)
	}
	if again := imp(ev("d@x", "2026-09-18T19:00:00+10:00", "Australia/Brisbane"), "again"); again.str("outcome") != "unchanged" {
		t.Errorf("again: %v", again.json)
	}
	// A wrong offset for the zone comes back on the import's findings.
	if wrong := imp(ev("e@x", "2026-07-15T10:00:00+11:00", "Australia/Melbourne"), "wrong offset"); codesIn(wrong)["zone_offset_mismatch"] != 1 {
		t.Errorf("wrong offset: %v", wrong.json)
	}

	// Adoption copies the start, zone included.
	mustOK(t, run(t, ws, "", "availability", "add", "--now", rnow, "--subject", ada, "--capacity", "PT6H", "--calendar", "2026-09/2026-12", "--clock", "08:00/23:00"), "supply")
	tt := addIntention(t, ws, "--title", "being someone who travels").str("id")
	mustOK(t, run(t, ws, "", "intention", "firm", tt), "firm terminus")
	in := addIntention(t, ws, "--title", "London show", "--duration", "PT1H", "--calendar", "2026-09/2026-12", "--serves", tt+":for-the-sake-of").str("id")
	ad := mustOK(t, run(t, ws, "", "commitment", "adopt", kept.str("id"), in, "--now", rnow), "adopt")
	if ad.json["resolution"].(map[string]any)["placement"].(map[string]any)["start"] != "2026-09-18T19:00:00+01:00[Europe/London]" ||
		!strings.Contains(readFile(t, ws, "intentions/"+in+".yaml"), "start: 2026-09-18T19:00:00+01:00[Europe/London]\n") {
		t.Errorf("adopt: %v", ad.json)
	}

	// Validate on hand-edited files: an unknown zone and a mismatch warn
	// (exit 0); a suffix on a timestamp or in a bad form is unparseable.
	path := filepath.Join(ws, "intentions", in+".yaml")
	body := readFileAt(t, path)
	edit := func(old, new string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(strings.Replace(body, old, new, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want := func(code string, exit int) {
		t.Helper()
		r := run(t, ws, "", "validate")
		if r.code != exit || codesIn(r)[code] == 0 {
			t.Errorf("%s: exit %d %v", code, r.code, r.json)
		}
	}
	edit("[Europe/London]", "[Mars/Olympus_Mons]")
	want("zone_unknown", 0)
	edit("2026-09-18T19:00:00+01:00[Europe/London]", "2026-09-18T05:00:00+11:00[Australia/Melbourne]")
	r := run(t, ws, "", "validate")
	for _, f := range listOf(r.json["findings"]) {
		m := f.(map[string]any)
		if m["code"] == "zone_offset_mismatch" && m["id"] == in {
			if msg := m["message"].(string); !strings.Contains(msg, "+11:00") || !strings.Contains(msg, "+10:00") || !strings.Contains(msg, "--replace") {
				t.Errorf("mismatch message: %s", msg)
			}
		}
	}
	if r.code != 0 || codesIn(r)["zone_offset_mismatch"] == 0 {
		t.Errorf("mismatch: %d %v", r.code, r.json)
	}
	edit("2026-09-18T19:00:00+01:00[Europe/London]", "2026-09-18T00:00:00Z[Europe/London]")
	if c := codesIn(run(t, ws, "", "validate")); c["zone_offset_mismatch"]+c["zone_unknown"] > 1 {
		// the adopted commitment still carries its own London start; the Z start adds nothing
		t.Errorf("Z start warned: %v", c)
	}
	for _, bad := range []string{"[+01:00]", "[Europe/London][u-ca=iso8601]", "[!Europe/London]"} {
		edit("[Europe/London]", bad)
		want("unparseable", 4)
	}
	edit("\ntimestamp: 2026-09-10T00:00:00Z\n", "\ntimestamp: 2026-09-10T00:00:00Z[UTC]\n")
	r = run(t, ws, "", "validate")
	found := false
	for _, f := range listOf(r.json["findings"]) {
		if m := f.(map[string]any); m["code"] == "unparseable" && strings.Contains(m["message"].(string), "timestamp") && strings.Contains(m["message"].(string), "only on a placement") {
			found = true
		}
	}
	if !found {
		t.Errorf("suffixed timestamp: %v", r.json)
	}
}

func TestSplitTerminus(t *testing.T) {
	retire := func(ws, id string, args ...string) result {
		return run(t, ws, "", append([]string{"intention", "retire", id}, args...)...)
	}
	firmTerminus := func(ws, title string) string {
		id := addIntention(t, ws, "--title", title).str("id")
		mustOK(t, run(t, ws, "", "intention", "firm", id), "firm "+title)
		return id
	}
	ws := initWS02(t)
	tt := firmTerminus(ws, "being someone who looks after their health")
	strong := firmTerminus(ws, "being someone who is strong in old age")
	calm := addIntention(t, ws, "--title", "being someone with a calm mind").str("id")
	sched := addIntention(t, ws, "--title", "Plan", "--duration", "PT1H", "--serves", strong+":for-the-sake-of").str("id")
	a := addIntention(t, ws, "--title", "Swim", "--duration", "PT1H", "--serves", tt+":for-the-sake-of").str("id")
	b := addIntention(t, ws, "--title", "Walk", "--duration", "PT1H", "--serves", tt+":for-the-sake-of").str("id")
	file := "intentions/" + tt + ".yaml"

	// Repeated successor, a scheduled entry, and only drafts: refused, nothing written.
	if r := retire(ws, tt, "--kind", "superseded", "--superseded-by", strong, "--superseded-by", strong); r.code != 2 || !strings.Contains(errMsg(r), "repeats") {
		t.Errorf("repeated: %d %s", r.code, errMsg(r))
	}
	if r := retire(ws, tt, "--kind", "superseded", "--superseded-by", strong, "--superseded-by", sched); r.code != 2 || !strings.Contains(errMsg(r), "not a terminus") {
		t.Errorf("scheduled entry: %d %s", r.code, errMsg(r))
	}
	drafty := addIntention(t, ws, "--title", "being someone who sleeps well").str("id")
	if r := retire(ws, tt, "--kind", "superseded", "--superseded-by", calm, "--superseded-by", drafty); r.code != 2 || !strings.Contains(errMsg(r), a) {
		t.Errorf("split into drafts: %d %s", r.code, errMsg(r))
	}
	if r := retire(ws, sched, "--kind", "superseded", "--superseded-by", a, "--superseded-by", b); r.code != 2 || !strings.Contains(errMsg(r), "only a terminus") {
		t.Errorf("split of a scheduled intention: %d %s", r.code, errMsg(r))
	}
	if strings.Contains(readFile(t, ws, file), "retired:") {
		t.Fatal("file changed after refusal")
	}

	// The split: written sorted as a block sequence, with a finding per dependent.
	r := mustOK(t, retire(ws, tt, "--kind", "superseded", "--superseded-by", calm, "--superseded-by", strong), "split")
	first, second := calm, strong
	if second < first {
		first, second = second, first
	}
	if !strings.Contains(readFile(t, ws, file), "  superseded_by:\n    - "+first+"\n    - "+second+"\n") {
		t.Errorf("file:\n%s", readFile(t, ws, file))
	}
	if got, _ := r.json["retired"].(map[string]any)["superseded_by"].([]any); len(got) != 2 || got[0] != first {
		t.Errorf("result superseded_by: %v", r.json["retired"])
	}
	if got, _ := r.obj()["retired"].(map[string]any)["superseded_by"].([]any); len(got) != 2 {
		t.Errorf("object superseded_by: %v", r.obj()["retired"])
	}
	fs, _ := r.json["findings"].([]any)
	ids := map[string]bool{}
	for _, f := range fs {
		m := f.(map[string]any)
		if m["code"] != "split_terminus" || m["severity"] != "info" {
			t.Errorf("finding: %v", m)
		}
		ids[m["id"].(string)] = true
	}
	if len(fs) != 2 || !ids[a] || !ids[b] {
		t.Errorf("split findings: %v", fs)
	}

	// validate: grounded through the firm successor, info only, exit 0.
	v := run(t, ws, "", "validate")
	if v.code != 0 || !strings.Contains(v.stdout, "split_terminus") || strings.Contains(v.stdout, "unserved") {
		t.Errorf("validate after split: %d %s", v.code, v.stdout)
	}
	// Re-pointing quiets the finding for that dependent.
	mustOK(t, run(t, ws, "", "intention", "edit", a, "--serves", strong+":for-the-sake-of"), "re-point")
	v = run(t, ws, "", "validate", "--json")
	for _, f := range v.json["findings"].([]any) {
		if m := f.(map[string]any); m["code"] == "split_terminus" && m["id"] == a {
			t.Errorf("re-pointed still reported: %v", m)
		}
	}

	// Other verbs take one successor.
	d1 := mustOK(t, run(t, ws, "", "desire", "add", "--title", "a"), "desire a").str("id")
	d2 := mustOK(t, run(t, ws, "", "desire", "add", "--title", "b"), "desire b").str("id")
	d3 := mustOK(t, run(t, ws, "", "desire", "add", "--title", "c"), "desire c").str("id")
	if r := run(t, ws, "", "desire", "retire", d1, "--kind", "superseded", "--superseded-by", d2, "--superseded-by", d3); r.code != 2 {
		t.Errorf("desire split: %d %s", r.code, errMsg(r))
	}
	av1 := addAvail(t, ws, "--calendar", "2026-W41", "--duration", "PT3H").str("id")
	av2 := addAvail(t, ws, "--calendar", "2026-W42", "--duration", "PT3H").str("id")
	av3 := addAvail(t, ws, "--calendar", "2026-W43", "--duration", "PT3H").str("id")
	if r := run(t, ws, "", "availability", "retire", av1, "--kind", "superseded", "--superseded-by", av2, "--superseded-by", av3); r.code != 2 {
		t.Errorf("availability split: %d %s", r.code, errMsg(r))
	}
	// A single successor is still a scalar.
	mustOK(t, run(t, ws, "", "desire", "retire", d1, "--kind", "superseded", "--superseded-by", d2), "desire superseded")
	if !strings.Contains(readFile(t, ws, "desires/"+d1+".yaml"), "superseded_by: "+d2+"\n") {
		t.Errorf("desire file:\n%s", readFile(t, ws, "desires/"+d1+".yaml"))
	}
}

// samePath compares two paths after resolving symlinks (macOS temp dirs live
// under /private).
func samePath(a, b string) bool {
	ra, _ := filepath.EvalSymlinks(a)
	rb, _ := filepath.EvalSymlinks(b)
	return ra != "" && ra == rb
}

func TestSkillSet(t *testing.T) {
	work := t.TempDir()
	cwd, _ := os.Getwd()
	_ = os.Chdir(work)
	defer func() { _ = os.Chdir(cwd) }()
	home := filepath.Join(work, "home")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	core := filepath.Join(work, ".claude", "skills", "intentions", "SKILL.md")
	cal := filepath.Join(work, ".claude", "skills", "intentions-calendar", "SKILL.md")
	target := func(r result, i int) map[string]any {
		ts, _ := r.json["targets"].([]any)
		if i >= len(ts) {
			t.Fatalf("no target %d: %v", i, r.json)
		}
		return ts[i].(map[string]any)
	}

	// show --skill selects; JSON names the skill; unknown is a usage error.
	if r := text(t, "", "skill", "show", "--skill", "intentions-calendar"); r.code != 0 || !strings.HasPrefix(r.stdout, "---\n") || !strings.Contains(r.stdout, "name: intentions-calendar") {
		t.Errorf("show calendar: %d %q", r.code, r.stdout[:60])
	}
	if r := run(t, "", "", "skill", "show"); r.str("skill") != "intentions" {
		t.Errorf("show --json skill: %v", r.json["skill"])
	}
	if r := run(t, "", "", "skill", "show", "--skill", "nope"); r.code != 2 {
		t.Errorf("unknown skill: %d", r.code)
	}
	if r := run(t, "", "", "skill", "show", "--harness", "agents-md", "--skill", "intentions"); r.code != 2 {
		t.Errorf("agents-md with --skill: %d", r.code)
	}

	// Cursor: the core rule opens with the intentions body; the calendar rule
	// carries the calendar description and body.
	cur := text(t, "", "skill", "show", "--harness", "cursor")
	if !strings.HasPrefix(cur.stdout, "---\ndescription: \"") || !strings.Contains(cur.stdout, "\nalwaysApply: false\n---\n<!-- installed by intentions dev; regenerate with: intentions skill install --harness cursor -->\n\nYou are drafting a person's plans") {
		t.Errorf("cursor core rule:\n%s", cur.stdout[:300])
	}
	calShow := run(t, "", "", "skill", "show", "--harness", "cursor", "--skill", "intentions-calendar")
	if c := calShow.str("content"); calShow.code != 0 || !strings.Contains(c, "This skill extends the `intentions` skill") || !strings.Contains(c, "## Rules for commitments") || strings.Contains(c, "You are drafting a person's plans") {
		t.Errorf("cursor calendar rule: %d", calShow.code)
	}

	// AGENTS.md section holds the whole set, core first, and names no skill.
	sec := run(t, "", "", "skill", "show", "--harness", "agents-md")
	c := sec.str("content")
	ci := strings.Index(c, "\n## intentions — planning with intentions\n")
	ri := strings.Index(c, "\n### intentions-calendar — commitments and the calendar\n")
	if _, has := sec.json["skill"]; has || ci < 0 || ri < ci || !strings.HasPrefix(c, "<!-- intentions:skill:start") || !strings.HasSuffix(c, "<!-- intentions:skill:end -->\n") {
		t.Errorf("agents-md section: skill=%v core=%d calendar=%d", sec.json["skill"], ci, ri)
	}

	// One skill selected: only its file, flattened shape.
	r := run(t, "", "", "skill", "install", "--skill", "intentions-calendar")
	if r.code != 0 || !samePath(r.str("path"), cal) || r.str("skill") != "intentions-calendar" || r.json["created"] != true {
		t.Fatalf("one skill: %v", r.json)
	}
	if _, err := os.Stat(core); err == nil {
		t.Error("core should not be written when only the calendar skill is selected")
	}

	// Missing: nothing installed for the core → check exits 4 naming it.
	_ = os.Remove(cal)
	r = run(t, "", "", "skill", "install", "--check")
	if r.code != 4 || target(r, 0)["status"] != "missing" || target(r, 1)["status"] != "missing" {
		t.Errorf("missing: %d %v", r.code, r.json)
	}

	// Installed before the split: an earlier binary wrote a core with the
	// calendar text still in it. Check reports the calendar skill missing and
	// the core differing; install updates the one and creates the other.
	cur0 := text(t, "", "skill", "show").stdout
	older := strings.Replace(cur0, "installed by intentions dev;", "installed by intentions 0.20.0;", 1)
	older = strings.Replace(older, "version: \"dev\"", "version: \"0.20.0\"", 1)
	older += "\n## Rules for commitments\n\nformerly here\n"
	_ = os.MkdirAll(filepath.Dir(core), 0o755)
	_ = os.WriteFile(core, []byte(older), 0o644)
	r = run(t, "", "", "skill", "install", "--check")
	if r.code != 4 || target(r, 0)["status"] != "differs" || target(r, 1)["status"] != "missing" || target(r, 1)["skill"] != "intentions-calendar" {
		t.Errorf("pre-split check: %d %v", r.code, r.json)
	}
	// A current core alone still fails the check: the calendar skill is missing.
	_ = os.WriteFile(core, []byte(cur0), 0o644)
	r = run(t, "", "", "skill", "install", "--check")
	if r.code != 4 || target(r, 0)["status"] != "ok" || target(r, 1)["status"] != "missing" {
		t.Errorf("core-only check: %d %v", r.code, r.json)
	}
	_ = os.WriteFile(core, []byte(older), 0o644)
	r = run(t, "", "", "skill", "install")
	if r.code != 0 || target(r, 0)["updated"] != true || target(r, 1)["created"] != true {
		t.Errorf("upgrade: %v", r.json)
	}
	plain := text(t, "", "skill", "install")
	if !strings.Contains(plain.stdout, "intentions skill") || !strings.Contains(plain.stdout, "intentions-calendar skill") {
		t.Errorf("plain lines should name each skill:\n%s", plain.stdout)
	}

	// Cursor writes one rule per skill.
	r = run(t, "", "", "skill", "install", "--harness", "cursor")
	if r.code != 0 || !samePath(target(r, 1)["path"].(string), filepath.Join(work, ".cursor", "rules", "intentions-calendar.mdc")) {
		t.Errorf("cursor set: %v", r.json)
	}

	// Copilot warning names each skill's other location.
	r = run(t, "", "", "skill", "install", "--harness", "copilot")
	ws, _ := r.json["warnings"].([]any)
	if r.code != 0 || len(ws) != 2 || !strings.Contains(ws[0].(string), ".claude/skills/intentions/SKILL.md") || !strings.Contains(ws[1].(string), ".claude/skills/intentions-calendar/SKILL.md") || !strings.Contains(ws[1].(string), "intentions-calendar skill") {
		t.Errorf("per-skill warnings: %v", ws)
	}
	for _, n := range []string{"intentions", "intentions-calendar"} {
		if _, err := os.Stat(filepath.Join(work, ".github", "skills", n, "SKILL.md")); err != nil {
			t.Errorf("copilot %s: %v", n, err)
		}
	}

	// User scope writes both, for claude and agents.
	mustOK(t, run(t, "", "", "skill", "install", "--user"), "user")
	mustOK(t, run(t, "", "", "skill", "install", "--harness", "agents", "--user"), "agents user")
	for _, dir := range []string{".claude", ".agents"} {
		for _, n := range []string{"intentions", "intentions-calendar"} {
			if _, err := os.Stat(filepath.Join(home, dir, "skills", n, "SKILL.md")); err != nil {
				t.Errorf("user %s %s: %v", dir, n, err)
			}
		}
	}

	// --dir writes the core by default, or the one skill named.
	r = mustOK(t, run(t, "", "", "skill", "install", "--dir", filepath.Join(work, "d0")), "dir")
	if got, _ := os.ReadFile(filepath.Join(work, "d0", "SKILL.md")); r.str("skill") != "intentions" || !strings.Contains(string(got), "name: intentions\n") {
		t.Errorf("--dir: %v", r.json)
	}
	r = run(t, "", "", "skill", "install", "--dir", filepath.Join(work, "d"), "--skill", "intentions-calendar")
	if got, _ := os.ReadFile(filepath.Join(work, "d", "SKILL.md")); r.code != 0 || !strings.Contains(string(got), "name: intentions-calendar") {
		t.Errorf("--dir --skill: %v", r.json)
	}
}
