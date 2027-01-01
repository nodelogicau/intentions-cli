package store

import (
	"strings"
	"testing"
	"time"

	"github.com/nodelogicau/intentions-cli/internal/model"
	"github.com/nodelogicau/intentions-cli/internal/temporal"
)

func TestMonthIsUTC(t *testing.T) {
	// Minted at 21:00 on 2026-12-31 UTC, which is 08:00 on 2027-01-01 in Melbourne.
	ms := time.Date(2026, 12, 31, 21, 0, 0, 0, time.UTC).UnixMilli()
	hex := "0123456789abcdef"
	var b strings.Builder
	for i := 11; i >= 0; i-- {
		b.WriteByte(hex[(ms>>(4*i))&15])
	}
	h := b.String()
	id := "int_" + h[:8] + "-" + h[8:] + "-7a91-b3f0-2d8e1a7c5b44"
	if m, ok := model.MonthOf(id); !ok || m != "2026-12" {
		t.Errorf("month of %s: %s %v", id, m, ok)
	}
	if got := RelPath(model.Format03, model.TypeIntention, id); got != "intentions/2026-12/"+id+".yaml" {
		t.Errorf("0.3 path: %s", got)
	}
	if got := RelPath(model.Format02, model.TypeIntention, id); got != "intentions/"+id+".yaml" {
		t.Errorf("0.2 path: %s", got)
	}
	if _, ok := model.MonthOf("int_handmade"); ok {
		t.Error("an id that is not a UUIDv7 has no month")
	}
}

func TestAWindowPastMidnightStaysInView(t *testing.T) {
	ws := initWS(t)
	ws.Config.Format = model.Format03
	ws.Config.Resolver.Timezone = "Australia/Melbourne"
	rec := sample(model.MintID(model.TypeIntention))
	cal, _ := temporal.ParseCalendar("2026-10-01/..")
	clk, _ := temporal.ParseClock("23:00/00:30")
	cad, _ := temporal.ParseCadence("FREQ=DAILY")
	rec.Window, rec.Cadence = &temporal.Window{Calendar: &cal, Clock: &clk}, &cad
	if err := ws.WriteObject(rec); err != nil {
		t.Fatal(err)
	}
	first := func(now time.Time) string {
		g, err := ws.Load()
		if err != nil {
			t.Fatal(err)
		}
		week, _ := temporal.ParseDuration("P1W")
		g.View(now, week)
		for _, id := range g.Order {
			if _, day, ok := model.SplitAddress(id); ok {
				return day
			}
		}
		return ""
	}
	loc, _ := time.LoadLocation("Australia/Melbourne")
	if got := first(time.Date(2026, 10, 10, 0, 10, 0, 0, loc)); got != "2026-10-09" {
		t.Errorf("at ten past midnight the night before is still open: %s", got)
	}
	if got := first(time.Date(2026, 10, 10, 0, 40, 0, 0, loc)); got != "2026-10-10" {
		t.Errorf("after it ends: %s", got)
	}
}
