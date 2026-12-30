package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/guilhermevini/johnnycat-cli/internal/api"
)

// verifyCmd compares a local file with what the environment delivers. The
// values of the environment come to this process, as in run, and are compared
// here: sending the file to the server would hand it values that may not even
// belong there. Only names are written.
func (a *app) verifyCmd() *cobra.Command {
	var format string
	var ignoreExtra bool
	cmd := &cobra.Command{
		Use: tr.VerifyUse.String(), Short: tr.VerifyShort.String(), Long: tr.VerifyLong.String(),
		Example: tr.VerifyExample.String(), Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if format != "" && !slices.Contains(verifyFormats, format) {
				return tr.BadFormat.Errorf(strings.Join(verifyFormats, ", "))
			}
			path, label := args[0], args[0]
			var b []byte
			var err error
			if path == "-" {
				label = tr.VerifyStdin.String()
				b, err = io.ReadAll(a.in)
			} else {
				b, err = os.ReadFile(path)
			}
			if err != nil {
				return err
			}
			var file map[string]string
			// The environment of a process is told apart by its NUL bytes, which no .env or JSON has.
			if format == "environ" || (format == "" && bytes.IndexByte(b, 0) >= 0) {
				file = parseEnviron(b)
			} else if file, _, err = parseVars(path, string(b), format); err != nil {
				return err
			}
			if len(file) == 0 {
				return tr.ImportEmpty.Errorf(label)
			}
			c, t, err := a.connect(cmd.Context())
			if err != nil {
				return err
			}
			ss, err := c.Secrets(cmd.Context(), t, true)
			if err != nil {
				return err
			}
			different, onlyFile, onlyEnv, equal := []string{}, []string{}, []string{}, 0
			there := map[string]bool{}
			for _, s := range ss {
				there[s.Name] = true
				switch v, ok := file[s.Name]; {
				case !ok:
					onlyEnv = append(onlyEnv, s.Name)
				case v != s.Value:
					different = append(different, s.Name)
				default:
					equal++
				}
			}
			ignored := 0
			for name := range file {
				if there[name] {
					continue
				}
				if ignoreExtra {
					ignored++
				} else {
					onlyFile = append(onlyFile, name)
				}
			}
			slices.Sort(different)
			slices.Sort(onlyFile)
			slices.Sort(onlyEnv)
			differs := len(different)+len(onlyFile)+len(onlyEnv) > 0
			if a.json {
				doc := map[string]any{
					"project_id": t.ProjectID, "environment": t.Name, "file": path,
					"different": different, "only_in_file": onlyFile, "only_in_environment": onlyEnv, "equal": equal,
				}
				if ignoreExtra {
					doc["ignored"] = ignored
				}
				if err := a.printJSON(doc); err != nil {
					return err
				}
			} else if differs {
				rows := [][]string{}
				for _, n := range different {
					rows = append(rows, []string{n, tr.DiffValue.String()})
				}
				for _, n := range onlyFile {
					rows = append(rows, []string{n, tr.VerifyOnlyInFile.Sprintf(label)})
				}
				for _, n := range onlyEnv {
					rows = append(rows, []string{n, tr.DiffOnlyIn.Sprintf(t.Name)})
				}
				slices.SortFunc(rows, func(x, y []string) int { return strings.Compare(x[0], y[0]) })
				if err := a.table(rows); err != nil {
					return err
				}
				fmt.Fprintln(a.err, tr.VerifySummary.Sprintf(equal, len(different), len(onlyFile), label, len(onlyEnv), t.Name))
			} else {
				fmt.Fprintln(a.err, tr.VerifyEqual.Sprintf(label, t.Name, equal))
			}
			if differs {
				return exitCode(1)
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&format, "format", "f", "", tr.FlagVerifyFormat.String())
	cmd.Flags().BoolVar(&ignoreExtra, "ignore-extra", false, tr.FlagIgnoreExtra.String())
	return a.jsonFlag(cmd)
}

var verifyFormats = []string{"env", "json", "environ"}

// parseEnviron reads NAME=VALUE entries separated by NUL, as in
// /proc/PID/environ and in `env -0`. That is the only form in which the
// environment of a process is not ambiguous: the output of plain `env` breaks
// a value of several lines into lines that look like other entries.
func parseEnviron(b []byte) map[string]string {
	out := map[string]string{}
	for _, entry := range bytes.Split(b, []byte{0}) {
		if name, value, ok := strings.Cut(string(entry), "="); ok && name != "" {
			out[name] = value
		}
	}
	return out
}

// copyCmd takes secrets from the current environment to another one, of this
// project or of another. The values go from one request to the next and are
// never written. It takes a person's login: a service token reaches one environment.
func (a *app) copyCmd() *cobra.Command {
	var to string
	var yes bool
	cmd := &cobra.Command{
		Use: tr.CopyUse.String(), Short: tr.CopyShort.String(), Long: tr.CopyLong.String() + "\n\n" + tr.ConfirmHelp.String(),
		Example: tr.CopyExample.String(), Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			if to == "" {
				return tr.CopyNeedTo.Errorf()
			}
			c, err := a.personClient()
			if err != nil {
				return err
			}
			if _, err := a.person(ctx, c); err != nil {
				return err
			}
			from, err := a.target(ctx, c)
			if err != nil {
				return err
			}
			ps, err := c.Projects(ctx)
			if err != nil {
				return err
			}
			// A linked folder has only the id: the name is for the messages.
			if from.Project == "" {
				from.Project = from.ProjectID
				for _, p := range ps {
					if p.ID == from.ProjectID {
						from.Project = p.Slug
					}
				}
			}
			ref, env, other := from.ProjectID, to, strings.Contains(to, "/")
			if other {
				ref, env, _ = strings.Cut(to, "/")
			}
			p, err := findProject(ps, ref)
			if err != nil {
				return err
			}
			if err := hasEnvironment(p, env); err != nil {
				return err
			}
			dest := api.Env{ProjectID: p.ID, Name: env, Project: p.Slug, Production: p.IsProduction(env)}
			source, destination := from.Project+"/"+from.Name, dest.Project+"/"+dest.Name
			if dest.ProjectID == from.ProjectID && dest.Name == from.Name {
				return tr.CopySame.Errorf(source)
			}
			// Every name is read before anything is written.
			set := map[string]string{}
			for _, name := range args {
				s, err := c.Secret(ctx, from, name)
				var ae *api.Error
				if errors.As(err, &ae) && ae.Status == 404 {
					return tr.CopyMissing.Errorf(source, name)
				}
				if err != nil {
					return err
				}
				set[name] = s.Value
			}
			if !yes {
				if err := a.confirm(cmd, c, dest, set, nil); err != nil {
					return err
				}
			}
			ch, err := c.Update(ctx, dest, set, nil)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(map[string]any{
					"from":    map[string]string{"project_id": from.ProjectID, "project": from.Project, "environment": from.Name},
					"to":      map[string]string{"project_id": dest.ProjectID, "project": dest.Project, "environment": dest.Name},
					"changed": append([]string{}, ch.Changed...),
				})
			}
			if len(ch.Changed) == 0 {
				fmt.Fprintln(a.err, tr.CopyUnchanged.Sprintf(destination))
				return nil
			}
			fmt.Fprint(a.err, tr.Copied.Sprintf(source, destination, strings.Join(ch.Changed, ", ")))
			return nil
		},
	}
	cmd.Flags().StringVar(&to, "to", "", tr.FlagCopyTo.String())
	return a.confirmFlags(cmd, &yes)
}
