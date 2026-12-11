package skills

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderStampsVersionAndMarker(t *testing.T) {
	out := string(Core().Render("v0.2.1"))
	if !strings.Contains(out, "\n  version: \"0.2.1\"\n") {
		t.Errorf("version not stamped:\n%s", out[:400])
	}
	head, body, ok := splitFrontmatter([]byte(out))
	if !ok {
		t.Fatal("frontmatter not found")
	}
	if !strings.HasPrefix(string(body), Marker("0.2.1")+"\n") {
		t.Errorf("marker not first body line: %q", string(body[:120]))
	}
	if !strings.Contains(string(head), "name: intentions") {
		t.Error("frontmatter lost")
	}
	if !HasMarker([]byte(out)) || HasMarker(Core().Raw()) {
		t.Error("HasMarker wrong")
	}
	if NormaliseVersion("") != "dev" || NormaliseVersion("v1.2.3") != "1.2.3" {
		t.Error("NormaliseVersion")
	}
}

func TestBodyEqualMasksVersions(t *testing.T) {
	a, b := Core().Render("0.2.1"), Core().Render("0.3.0-5-gabc")
	if bytes.Equal(a, b) {
		t.Fatal("renders should differ by version")
	}
	if !BodyEqual(a, b) {
		t.Error("BodyEqual should ignore version")
	}
	if !BodyEqual(a, Core().Raw()) {
		t.Error("rendered body must equal the committed file apart from version/marker")
	}
	changed := bytes.Replace(b, []byte("## The loop"), []byte("## The loop!"), 1)
	if BodyEqual(a, changed) {
		t.Error("real body change must be detected")
	}
}

func TestRenderIdempotent(t *testing.T) {
	once := Core().Render("1.0.0")
	// Rendering output that already has a marker must not double it.
	twice := (&Skill{Name: CoreName, raw: once}).Render("1.0.0")
	if !bytes.Equal(once, twice) {
		t.Errorf("not idempotent:\n%s\n---\n%s", once[:300], twice[:300])
	}
}

func TestCRLFInputIsNormalised(t *testing.T) {
	crlf := bytes.ReplaceAll(Core().Render("1.0.0"), []byte("\n"), []byte("\r\n"))
	if !HasMarker(crlf) {
		t.Error("HasMarker should tolerate CRLF")
	}
	if !BodyEqual(crlf, Core().Render("2.0.0")) {
		t.Error("BodyEqual should tolerate CRLF")
	}
	out := (&Skill{Name: CoreName, raw: crlf}).Render("3.0.0")
	if bytes.Contains(out, []byte("\r")) || !bytes.Contains(out, []byte("version: \"3.0.0\"")) {
		t.Errorf("CRLF embed should render as LF with stamp:\n%s", out[:200])
	}
}

func TestCursorRule(t *testing.T) {
	out := string(Core().RenderCursorRule("1.2.3"))
	want := "---\ndescription: \"" + Core().Description() + "\"\nalwaysApply: false\n---\n<!-- installed by intentions 1.2.3; regenerate with: intentions skill install --harness cursor -->\n\nYou are drafting a person's plans"
	if !strings.HasPrefix(out, want) {
		t.Errorf("cursor rule shape:\n%s", out[:300])
	}
	if Core().Description() == "" || strings.Contains(Core().Description(), "\n") {
		t.Errorf("description: %q", Core().Description())
	}
	if !HasMarker([]byte(out)) || !BodyEqual([]byte(out), Core().RenderCursorRule("9.9.9")) {
		t.Error("marker/mask for cursor variant")
	}
	if strings.Contains(out, "name: intentions") {
		t.Error("skill frontmatter leaked into cursor rule")
	}
}

func TestAgentsSectionAndSplice(t *testing.T) {
	sec := RenderAgentsSection("1.0.0")
	s := string(sec)
	if !strings.HasPrefix(s, SectionStart("1.0.0")+"\n## intentions — planning with intentions\n") || !strings.HasSuffix(s, "\n"+SectionEnd+"\n") {
		t.Fatalf("section shape:\n%s ... %s", s[:200], s[len(s)-80:])
	}
	if !strings.Contains(s, "\n### The loop\n") || strings.Contains(s, "\n## The loop\n") {
		t.Error("headings not demoted")
	}
	// A '#' inside the fenced diagram must not be touched.
	if !strings.Contains(s, "intentions workspace --json                  # which workspace, found how (exit 5 = none)") {
		t.Error("fenced content altered")
	}
	// Create.
	out, err := SpliceSection(nil, sec)
	if err != nil || string(out) != s {
		t.Errorf("create: %v", err)
	}
	// Append after user content.
	user := "# My project\n\nBuild with make.\n"
	out, err = SpliceSection([]byte(user), sec)
	if err != nil || !strings.HasPrefix(string(out), user+"\n"+SectionStart("1.0.0")) {
		t.Errorf("append:\n%s", out)
	}
	// Replace in place, surroundings byte-identical.
	above, below := "# Above\n\nkeep me\n\n", "\n# Below\n\nand me\n"
	file := above + string(RenderAgentsSection("0.1.0")) + below
	out, err = SpliceSection([]byte(file), RenderAgentsSection("2.0.0"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(out), above) || !strings.HasSuffix(string(out), below) || !strings.Contains(string(out), "installed by intentions 2.0.0") || strings.Contains(string(out), "0.1.0") {
		t.Errorf("replace:\n%s", out)
	}
	start, end, ok, broken := FindSection(out)
	if !ok || broken || string(out[start:end]) != string(RenderAgentsSection("2.0.0")) {
		t.Error("FindSection bounds")
	}
	if !BodyEqual(out[start:end], sec) {
		t.Error("sections from different versions should be body-equal")
	}
	// Broken markers.
	brokenFile := above + SectionStart("1.0.0") + "\nhalf\n"
	if _, err := SpliceSection([]byte(brokenFile), sec); err == nil {
		t.Error("broken section should be refused")
	}
	if _, _, _, b := FindSection([]byte(brokenFile)); !b {
		t.Error("FindSection should flag broken")
	}
}

func TestSetShape(t *testing.T) {
	if got := strings.Join(Names(), ","); got != "intentions,intentions-calendar" {
		t.Fatalf("set order: %s", got)
	}
	for _, sk := range Set() {
		if sk.FrontmatterName() != sk.Name {
			t.Errorf("%s: frontmatter name %q differs from its directory", sk.Name, sk.FrontmatterName())
		}
		if sk.Description() == "" || strings.Contains(sk.Description(), "\n") {
			t.Errorf("%s: description %q", sk.Name, sk.Description())
		}
		out := sk.Render("v0.2.1")
		if !strings.Contains(string(out), "\n  version: \"0.2.1\"\n") || !strings.Contains(string(out), "\n---\n"+Marker("0.2.1")+"\n") {
			t.Errorf("%s: version or marker missing", sk.Name)
		}
		if !BodyEqual(out, sk.Raw()) || !BodyEqual(out, sk.Render("9.9.9")) {
			t.Errorf("%s: body must equal the committed file apart from version", sk.Name)
		}
	}
	if _, ok := ByName("nope"); ok {
		t.Error("ByName should miss an unknown skill")
	}
}

func TestCalendarSplit(t *testing.T) {
	core := string(Core().Body())
	cal, ok := ByName("intentions-calendar")
	if !ok {
		t.Fatal("calendar skill missing")
	}
	cb := string(cal.Body())
	for _, only := range []string{"## Rules for commitments", "commitment import --event", "--external <", "hold_imported", "zone_offset_mismatch", "calendar_addresses_missing", "directed_at_no_one"} {
		if strings.Contains(core, only) || !strings.Contains(cb, only) {
			t.Errorf("%q must live only in the calendar skill", only)
		}
	}
	for _, want := range []string{"## Commitments and the calendar", "`intentions-calendar`", "Read it before you do any of these", "everyone at `tentative`", "**A party's status is theirs.**", "only\n  when the person has told you to", "List before you add"} {
		if !strings.Contains(core, want) {
			t.Errorf("core should keep %q", want)
		}
	}
	for _, row := range []string{"| Record a calendar hold |", "| Is this event my hold? |", "| Answer a commitment |", "| Cancel a commitment |", "| What is outstanding |", "| Import a calendar event |", "| An event is an intention's occasion |"} {
		if strings.Contains(core, row) || !strings.Contains(cb, row) {
			t.Errorf("verb row %q belongs only to the calendar skill", row)
		}
	}
	opening := strings.SplitN(strings.TrimSpace(cb), "\n\n", 2)[0]
	if !strings.Contains(opening, "extends the `intentions` skill") || !strings.Contains(opening, "read it first") {
		t.Error("calendar should open by naming the skill it extends and saying to read it first")
	}
	for _, want := range []string{"time_zone", "DTSTART;TZID=", "calendar.addresses", "commitment adopt", "list --external <uid>"} {
		if !strings.Contains(cb, want) {
			t.Errorf("calendar should teach %q", want)
		}
	}
}

func TestAgentsSectionCarriesTheSet(t *testing.T) {
	s := string(RenderAgentsSection("1.0.0"))
	ci := strings.Index(s, "\n## intentions — planning with intentions\n")
	ri := strings.Index(s, "\n### intentions-calendar — commitments and the calendar\n")
	if ci < 0 || ri < ci {
		t.Fatalf("section should hold core then calendar:\n%s", s[:200])
	}
	if !strings.Contains(s[ri:], "\n#### Rules for commitments\n") || strings.Contains(s, "\n### Rules for commitments\n") {
		t.Error("calendar headings should be demoted two levels")
	}
	if !strings.Contains(s[:ri], "\n### The loop\n") {
		t.Error("core headings should be demoted one level")
	}
}

func TestCalendarCursorRule(t *testing.T) {
	cal, _ := ByName("intentions-calendar")
	out := string(cal.RenderCursorRule("1.0.0"))
	if !strings.HasPrefix(out, "---\ndescription: \""+cal.Description()+"\"\nalwaysApply: false\n---\n") || !strings.Contains(out, "This skill extends") {
		t.Errorf("calendar cursor rule:\n%s", out[:300])
	}
}
