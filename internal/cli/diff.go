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
			var here, there map[string]string // name -> where it is inherited from, or ""
			if namesOnly {
				// Names alone come from the two lists: nothing is compared and nothing is recorded.
				d, here, there, err = compareNames(cmd, c, t, other)
			} else {
				d, err = c.Compare(ctx, t, other)
			}
			if err != nil {
				return err
			}
			differs := len(d.OnlyHere)+len(d.OnlyThere)+len(d.Different) > 0
			// The comparison is of what each side delivers. Saying which names are
			// inherited takes the two lists of names, which are not recorded as reads.
			if here == nil && (differs || a.json) {
				if here, err = origins(cmd, c, t); err != nil {
					return err
				}
				if there, err = origins(cmd, c, api.Env{ProjectID: t.ProjectID, Name: other}); err != nil {
					return err
				}
			}
			inherited := func(of map[string]string) map[string]string {
				out := map[string]string{}
				for name, from := range of {
					if from != "" {
						out[name] = from
					}
				}
				return out
			}
			// note adds, to what is said of a name, the sides where it is inherited.
			note := func(text, name string, sides ...string) string {
				for _, side := range sides {
					of := here
					if side == other {
						of = there
					}
					if from := of[name]; from != "" {
						text += " (" + tr.DiffInherited.Sprintf(side, from) + ")"
					}
				}
				return text
			}
			if a.json {
				doc := map[string]any{
					"project_id": t.ProjectID, "environment": t.Name, "with": other,
					"only_in_environment": d.OnlyHere, "only_in_with": d.OnlyThere,
					"common":                   d.Equal + len(d.Different),
					"inherited_in_environment": inherited(here), "inherited_in_with": inherited(there),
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
					rows = append(rows, []string{n, note(tr.DiffOnlyIn.Sprintf(t.Name), n, t.Name)})
				}
				for _, n := range d.OnlyThere {
					rows = append(rows, []string{n, note(tr.DiffOnlyIn.Sprintf(other), n, other)})
				}
				for _, n := range d.Different {
					rows = append(rows, []string{n, note(tr.DiffValue.String(), n, t.Name, other)})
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

// origins lists the names of an environment and, for the inherited ones, where
// they come from. Only names are asked for.
func origins(cmd *cobra.Command, c *api.Client, e api.Env) (map[string]string, error) {
	ss, err := c.Secrets(cmd.Context(), e, false)
	out := map[string]string{}
	for _, s := range ss {
		out[s.Name] = s.InheritedFrom
	}
	return out, err
}

func compareNames(cmd *cobra.Command, c *api.Client, t api.Env, other string) (d api.Comparison, here, there map[string]string, err error) {
	if here, err = origins(cmd, c, t); err != nil {
		return
	}
	if there, err = origins(cmd, c, api.Env{ProjectID: t.ProjectID, Name: other}); err != nil {
		return
	}
	d.OnlyHere, d.OnlyThere = []string{}, []string{}
	for n := range here {
		if _, ok := there[n]; ok {
			d.Equal++
		} else {
			d.OnlyHere = append(d.OnlyHere, n)
		}
	}
	for n := range there {
		if _, ok := here[n]; !ok {
			d.OnlyThere = append(d.OnlyThere, n)
		}
	}
	slices.Sort(d.OnlyHere)
	slices.Sort(d.OnlyThere)
	return
}
