package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/nodelogicau/intentions-cli/internal/apperr"
	"github.com/nodelogicau/intentions-cli/internal/query"
	"github.com/nodelogicau/intentions-cli/internal/render"
	"github.com/nodelogicau/intentions-cli/internal/store"
)

func (a *app) validateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate",
		Short: "Check the whole workspace; exits 4 on any error",
		Args:  cobra.NoArgs,
		RunE: a.run(func(cmd *cobra.Command, args []string) error {
			ws, err := a.openWorkspace()
			if err != nil {
				return err
			}
			g, err := ws.Load()
			if err != nil {
				return err
			}
			report := query.Validate(ws, g)
			out := map[string]any{"findings": report.Findings, "counts": report.Counts, "ok": !report.HasErrors()}
			if err := a.emit(out, func(w io.Writer) {
				for _, f := range report.Findings {
					where := f.ID
					if where == "" {
						where = f.Path
					}
					fmt.Fprintf(w, "%-7s %-20s %s: %s\n", f.Severity, f.Code, where, f.Message)
				}
				fmt.Fprintf(w, "%d errors, %d warnings, %d info\n", report.Counts[query.SeverityError], report.Counts[query.SeverityWarning], report.Counts[query.SeverityInfo])
			}); err != nil {
				return err
			}
			if report.HasErrors() {
				return checkFailed()
			}
			return nil
		}),
	}
}

func (a *app) migrateCmd() *cobra.Command {
	var check, prune bool
	cmd := &cobra.Command{
		Use:   "migrate [--check] [--prune]",
		Short: "Move a workspace to intentions/0.3, or move misplaced files on one that is there: the person's act",
		Long: `migrate moves a workspace to intentions/0.3: each file goes to the month its
id was minted in, with its content unchanged, format is rewritten and the index
rebuilt. It refuses, writing nothing, while a recurring intention has no start
date, an id yields no month, or an object has two files that differ.

A 0.1 workspace is first rewritten under 0.2: each commitment's origin as a
plain value with a resolution field, availability's duration as capacity and
conditional as activities, every version recomputed, and every acknowledgement
whose counterpart changed only by the migration carried across so nothing
lapses. It refuses while any intention reaches no firm terminus, naming them,
so the walk-up comes first.

--prune also deletes the instances that say nothing beyond their rule: never
placed, edited, retired, acknowledged or referred to. Each is computed from the
cadence again afterwards. They are listed on stderr before any is deleted.

Merge or close open branches first. A branch cut before the migration adds
files at the old paths when it is merged; run migrate again to move them. Run
it on a clean checkout and review the diff; --check reports what would change
and writes nothing.`,
		Args: cobra.NoArgs,
		RunE: a.run(func(cmd *cobra.Command, args []string) error {
			ws, err := a.openWorkspace()
			if err != nil {
				return err
			}
			plan, err := ws.Migrate(store.MigrateOptions{Check: check, Prune: prune, Listed: func(p store.Plan) error {
				_, err := fmt.Fprintf(a.stderr, "deleting %d instance(s), keeping %d\n%s", len(p.Pruned), p.Kept, p.PruneList())
				return err
			}})
			if err != nil {
				return err
			}
			return a.emit(render.Migration(plan, check), func(w io.Writer) { fmt.Fprint(w, plan.String()) })
		}),
	}
	cmd.Flags().BoolVar(&check, "check", false, "report what would change and write nothing")
	cmd.Flags().BoolVar(&prune, "prune", false, "also delete instances that say nothing beyond their rule")
	return cmd
}

func (a *app) indexCmd() *cobra.Command {
	var check bool
	cmd := &cobra.Command{
		Use:   "index",
		Short: "Rebuild index.yaml from the object files, or with --check verify it and exit 4 on drift",
		Args:  cobra.NoArgs,
		RunE: a.run(func(cmd *cobra.Command, args []string) error {
			ws, err := a.openWorkspace()
			if err != nil {
				return err
			}
			g, err := ws.Load()
			if err != nil {
				return err
			}
			rebuilt := store.Rebuild(g)
			if check {
				committed, err := ws.ReadIndex()
				if err != nil {
					return &ExitError{Code: apperr.ExitCheckFailed, ErrCode: "check_failed", Err: fmt.Errorf("%v; run `intentions index` to regenerate", err)}
				}
				d := store.Compare(committed, rebuilt)
				out := map[string]any{"ok": d.Empty(), "missing": d.Missing, "extra": d.Extra, "changed": d.Changed, "entries": len(rebuilt.Entries)}
				if err := a.emit(out, func(w io.Writer) {
					if d.Empty() {
						fmt.Fprintf(w, "index.yaml matches %d object files\n", len(rebuilt.Entries))
						return
					}
					for _, id := range d.Missing {
						fmt.Fprintf(w, "missing  %s\n", id)
					}
					for _, id := range d.Extra {
						fmt.Fprintf(w, "extra    %s\n", id)
					}
					for _, id := range d.Changed {
						fmt.Fprintf(w, "changed  %s\n", id)
					}
				}); err != nil {
					return err
				}
				if !d.Empty() {
					return checkFailed()
				}
				return nil
			}
			if err := ws.WriteIndex(rebuilt); err != nil {
				return err
			}
			out := map[string]any{"entries": len(rebuilt.Entries), "unreadable": g.Unreadable}
			if len(g.Unreadable) > 0 {
				for _, u := range g.Unreadable {
					a.warnings = append(a.warnings, fmt.Sprintf("%s could not be read and is not indexed: %s", u.Path, u.Err))
				}
			}
			return a.emit(out, func(w io.Writer) {
				fmt.Fprintf(w, "Wrote index.yaml with %d entries\n", len(rebuilt.Entries))
			})
		}),
	}
	cmd.Flags().BoolVar(&check, "check", false, "verify the committed index against a rebuild instead of writing")
	return cmd
}
