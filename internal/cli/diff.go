package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/guilhermevini/johnnycat-cli/internal/api"
)

// diffCmd compares two environments of the project. It never shows values: the
// server answers only which names differ. It exits with 1 when there is a
// difference, as diff does, so a pipeline can ask "does stg have all that prd has?".
func (a *app) diffCmd() *cobra.Command {
	var namesOnly bool
	cmd := &cobra.Command{
		Use: tr.DiffUse.String(), Short: tr.DiffShort.String(), Long: tr.DiffLong.String(),
		Example: tr.DiffExample.String(), Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, other := cmd.Context(), args[len(args)-1]
			if len(args) == 2 {
				a.env = args[0]
			}
			c, t, err := a.connect(ctx)
			if err != nil {
				return err
			}
			if t.Name == other {
				return tr.DiffSame.Errorf()
			}
			var d api.Comparison
			if namesOnly {
				// Names alone come from the two lists: nothing is compared and nothing is recorded.
				d, err = compareNames(cmd, c, t, other)
			} else {
				d, err = c.Compare(ctx, t, other)
			}
			if err != nil {
				return err
			}
			differs := len(d.OnlyHere)+len(d.OnlyThere)+len(d.Different) > 0
			if a.json {
				doc := map[string]any{
					"project_id": t.ProjectID, "environment": t.Name, "with": other,
					"only_in_environment": d.OnlyHere, "only_in_with": d.OnlyThere,
					"common": d.Equal + len(d.Different),
				}
				if !namesOnly {
					doc["different"] = d.Different
				}
				if err := a.printJSON(doc); err != nil {
					return err
				}
			} else if differs {
				rows := [][]string{}
				for _, n := range d.OnlyHere {
					rows = append(rows, []string{n, tr.DiffOnlyIn.Sprintf(t.Name)})
				}
				for _, n := range d.OnlyThere {
					rows = append(rows, []string{n, tr.DiffOnlyIn.Sprintf(other)})
				}
				for _, n := range d.Different {
					rows = append(rows, []string{n, tr.DiffValue.String()})
				}
				slices.SortFunc(rows, func(x, y []string) int { return strings.Compare(x[0], y[0]) })
				if err := a.table(rows); err != nil {
					return err
				}
			} else if namesOnly {
				fmt.Fprintln(a.err, tr.DiffNoneNames.Sprintf(t.Name, other, d.Equal))
			} else {
				fmt.Fprintln(a.err, tr.DiffNone.Sprintf(t.Name, other, d.Equal))
			}
			if differs {
				return exitCode(1)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&namesOnly, "names-only", false, tr.FlagNamesOnly.String())
	return a.jsonFlag(cmd)
}

func compareNames(cmd *cobra.Command, c *api.Client, t api.Env, other string) (d api.Comparison, err error) {
	names := func(e api.Env) (map[string]bool, error) {
		ss, err := c.Secrets(cmd.Context(), e, false)
		set := map[string]bool{}
		for _, s := range ss {
			set[s.Name] = true
		}
		return set, err
	}
	here, err := names(t)
	if err != nil {
		return d, err
	}
	there, err := names(api.Env{ProjectID: t.ProjectID, Name: other})
	if err != nil {
		return d, err
	}
	d.OnlyHere, d.OnlyThere = []string{}, []string{}
	for n := range here {
		if there[n] {
			d.Equal++
		} else {
			d.OnlyHere = append(d.OnlyHere, n)
		}
	}
	for n := range there {
		if !here[n] {
			d.OnlyThere = append(d.OnlyThere, n)
		}
	}
	slices.Sort(d.OnlyHere)
	slices.Sort(d.OnlyThere)
	return d, nil
}
