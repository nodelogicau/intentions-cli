package resolve

import (
	"fmt"
	"sort"
	"time"

	"github.com/nodelogicau/intentions-cli/internal/model"
	"github.com/nodelogicau/intentions-cli/internal/temporal"
)

// Skip records an occurrence generation did not materialise and why.
type Skip struct {
	Recurring  string `json:"recurring"`
	Occurrence string `json:"occurrence"`
	Reason     string `json:"reason"`
	Existing   string `json:"existing,omitempty"`
}

// GenerateOptions bound a generation run.
type GenerateOptions struct {
	Range     temporal.Interval // the horizon to generate over
	Only      []string          // recurring intention ids; empty means all
	Source    model.Source
	Timestamp time.Time
}

// Generate materialises instances of every active recurring intention (or of
// the named ones) for each occurrence within the range that has no instance
// yet, active or retired. Instances are written immediately and added to the
// graph. It is refused under intentions/0.3, where occurrences are computed.
func Generate(e Env, opts GenerateOptions) ([]*model.Intention, []Skip, error) {
	if model.Derives(e.G.Format) {
		return nil, nil, refuse("generate has nothing to do under %s: occurrences are computed from the cadence, and one is written when something is done to it. `intentions occurrences` (the occurrences tool) lists them", model.Format03)
	}
	var created []*model.Intention
	var skipped []Skip
	only := map[string]bool{}
	for _, id := range opts.Only {
		only[id] = true
	}
	for _, rec := range e.G.Intentions() {
		if !rec.IsRecurring() || rec.Retired != nil || rec.InstanceOf() != "" {
			continue
		}
		if len(only) > 0 && !only[rec.ID] {
			continue
		}
		if rec.HeldAsHabit() {
			// A habit has no plan. Say so only when the run named it.
			if only[rec.ID] {
				skipped = append(skipped, Skip{Recurring: rec.ID, Reason: "held as habit, so it needs no plan; clear habit to plan it again"})
			}
			continue
		}
		if rec.Window == nil || rec.Window.Calendar == nil {
			skipped = append(skipped, Skip{Recurring: rec.ID, Reason: "no calendar anchor to expand within"})
			continue
		}
		ctx := e.Ctx
		ctx.Horizon = &opts.Range
		days, err := temporal.Expand(*rec.Cadence, *rec.Window, ctx)
		if err != nil {
			return created, skipped, fmt.Errorf("%s: %v", rec.ID, err)
		}
		existing := map[string]*model.Intention{}
		for _, inst := range e.G.Instances(rec.ID) {
			existing[inst.Occurrence] = inst
		}
		for _, day := range days {
			occ := day.String()
			if prior, ok := existing[occ]; ok {
				reason := "instance exists"
				if prior.Retired != nil {
					reason = "instance retired (" + prior.Retired.Kind + ")"
				}
				skipped = append(skipped, Skip{Recurring: rec.ID, Occurrence: occ, Reason: reason, Existing: prior.ID})
				continue
			}
			inst := model.Materialised(model.Derive(rec, day), opts.Source, opts.Timestamp)
			if err := e.WS.WriteObject(inst); err != nil {
				return created, skipped, err
			}
			e.G.Add(inst)
			created = append(created, inst)
		}
	}
	sort.Slice(created, func(i, j int) bool { return created[i].ID < created[j].ID })
	return created, skipped, nil
}

// GenerateForRange materialises what in's own range needs before it is
// ranked, and returns the ids written. Under intentions/0.3 nothing is.
func GenerateForRange(e Env, in *model.Intention, src model.Source) ([]string, error) {
	generated := []string{}
	if model.Derives(e.G.Format) || in.Window == nil {
		return generated, nil
	}
	r, reason := temporal.ResolutionRange(*in.Window, e.Ctx, e.Horizon)
	if reason != "" {
		return generated, nil
	}
	created, _, err := Generate(e, GenerateOptions{Range: r, Source: src, Timestamp: e.Ctx.Now})
	if err != nil {
		return nil, err
	}
	for _, c := range created {
		generated = append(generated, c.ID)
	}
	return generated, nil
}
