package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"golang.org/x/term"
	"gopkg.in/yaml.v3"

	"github.com/guilhermevini/johnnycat-cli/internal/api"
	"github.com/guilhermevini/johnnycat-cli/internal/dotenv"
	"github.com/guilhermevini/johnnycat-cli/internal/i18n"
	"github.com/guilhermevini/johnnycat-cli/internal/jsonenv"
)

func (a *app) table(rows [][]string) error {
	w := tabwriter.NewWriter(a.out, 0, 4, 2, ' ', 0)
	for _, r := range rows {
		fmt.Fprintln(w, strings.Join(r, "\t"))
	}
	return w.Flush()
}

func (a *app) secretsCmd() *cobra.Command {
	var show bool
	list := func(cmd *cobra.Command, _ []string) error {
		c, t, err := a.connect(cmd.Context())
		if err != nil {
			return err
		}
		ss, err := c.Secrets(cmd.Context(), t, show)
		if err != nil {
			return err
		}
		if a.json {
			list := make([]map[string]any, 0, len(ss))
			for _, s := range ss {
				m := map[string]any{"name": s.Name, "version": s.Version, "updated_by": s.UpdatedBy, "updated_at": s.UpdatedAt, "origin": "own"}
				if s.InheritedFrom != "" {
					m["origin"], m["inherited_from"] = "inherited", s.InheritedFrom
				}
				if show {
					m["value"] = s.Value
				}
				list = append(list, m)
			}
			return a.printJSON(map[string]any{"project_id": t.ProjectID, "environment": t.Name, "secrets": list})
		}
		head := []string{tr.ColName.String(), tr.ColVersion.String(), tr.ColChangedBy.String(), tr.ColChangedAt.String()}
		if show {
			head = slices.Insert(head, 1, tr.ColValue.String())
		}
		// The origin only takes a column where something is inherited.
		inherits := slices.ContainsFunc(ss, func(s api.Secret) bool { return s.InheritedFrom != "" })
		if inherits {
			head = append(head, tr.ColOrigin.String())
		}
		rows := [][]string{head}
		for _, s := range ss {
			row := []string{s.Name, fmt.Sprint(s.Version), s.UpdatedBy, s.UpdatedAt.Local().Format(tr.DateLayout.String())}
			if inherits && s.InheritedFrom != "" {
				row = append(row, tr.OriginInherited.Sprintf(s.InheritedFrom))
			} else if inherits {
				row = append(row, tr.OriginOwn.String())
			}
			if show {
				// %q keeps line breaks and terminal escapes from messing up the table.
				row = slices.Insert(row, 1, fmt.Sprintf("%q", s.Value))
			}
			rows = append(rows, row)
		}
		return a.table(rows)
	}
	root := &cobra.Command{Use: "secrets", Short: tr.SecretsShort.String(), Args: cobra.NoArgs, RunE: list}
	root.Flags().BoolVar(&show, "show", false, tr.FlagShow.String())
	a.jsonFlag(root)
	root.AddCommand(a.getCmd(), a.setCmd(), a.deleteCmd(), a.importCmd(), a.downloadCmd(), a.diffCmd(), a.verifyCmd(), a.copyCmd())
	return root
}

func (a *app) getCmd() *cobra.Command {
	return &cobra.Command{
		Use: tr.GetUse.String(), Short: tr.GetShort.String(), Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, t, err := a.connect(cmd.Context())
			if err != nil {
				return err
			}
			s, err := c.Secret(cmd.Context(), t, args[0])
			if err != nil {
				return err
			}
			fmt.Fprintln(a.out, s.Value)
			return nil
		},
	}
}

func (a *app) setCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use: tr.SetUse.String(), Short: tr.SetShort.String(),
		Long:    tr.SetLong.String() + "\n\n" + tr.ConfirmHelp.String(),
		Example: tr.SetExample.String(),
		Args:    cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			set := map[string]string{}
			if len(args) == 1 && !strings.Contains(args[0], "=") {
				v, err := a.readValue(args[0])
				if err != nil {
					return err
				}
				set[args[0]] = v
			} else {
				for _, arg := range args {
					k, v, ok := strings.Cut(arg, "=")
					if !ok {
						return tr.SetBadFormat.Errorf(arg)
					}
					set[k] = v
				}
			}
			return a.update(cmd, set, nil, yes, nil)
		},
	}
	return a.confirmFlags(cmd, &yes)
}

func (a *app) readValue(name string) (string, error) {
	if a.interactive() {
		fmt.Fprint(a.err, tr.ValuePrompt.Sprintf(name))
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(a.err)
		return string(b), err
	}
	b, err := io.ReadAll(a.in)
	if err != nil {
		return "", err
	}
	// `echo value |` adds a line break that is not part of the value.
	v := strings.TrimSuffix(strings.TrimSuffix(string(b), "\n"), "\r")
	if v == "" {
		// An agent or script with closed input would set an empty value by accident.
		return "", tr.EmptyStdin.Errorf(name, name)
	}
	return v, nil
}

func (a *app) deleteCmd() *cobra.Command {
	var yes bool
	return a.confirmFlags(&cobra.Command{
		Use: tr.DeleteUse.String(), Short: tr.DeleteShort.String(), Long: tr.ConfirmHelp.String(), Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error { return a.update(cmd, nil, args, yes, nil) },
	}, &yes)
}

func (a *app) importCmd() *cobra.Command {
	var yes bool
	var format string
	cmd := &cobra.Command{
		Use: tr.ImportUse.String(), Short: tr.ImportShort.String(),
		Long: tr.ImportLong.String() + "\n\n" + tr.ConfirmHelp.String(),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if format != "" && !slices.Contains(importFormats, format) {
				return tr.BadFormat.Errorf(strings.Join(importFormats, ", "))
			}
			b, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}
			set, skipped, err := parseVars(args[0], string(b), format)
			if err != nil {
				return err
			}
			if len(set) == 0 {
				return tr.ImportEmpty.Errorf(args[0])
			}
			var extra map[string]any
			if skipped != nil {
				extra = map[string]any{"skipped": skipped}
			}
			if err := a.update(cmd, set, nil, yes, extra); err != nil {
				return err
			}
			a.reportSkipped(skipped)
			return nil
		},
	}
	cmd.Flags().StringVarP(&format, "format", "f", "", tr.FlagImportFormat.String())
	return a.confirmFlags(cmd, &yes)
}

var importFormats = []string{"env", "json"}

// isJSON decides the format of a file to import: the --format flag, then the
// .json extension, then the content. A .env never starts with { [ or /.
func isJSON(path, src, format string) bool {
	if format != "" {
		return format == "json"
	}
	if strings.EqualFold(filepath.Ext(path), ".json") {
		return true
	}
	src = strings.TrimLeft(strings.TrimPrefix(src, "\ufeff"), " \t\r\n")
	return src != "" && strings.IndexByte("{[/", src[0]) >= 0
}

// parseVars reads a .env or JSON file. skipped is nil for .env and a list,
// maybe empty, for JSON: the paths that had no value to import.
func parseVars(path, src, format string) (set map[string]string, skipped []string, err error) {
	if isJSON(path, src, format) {
		set, skipped, err = jsonenv.Parse(src)
		skipped = append([]string{}, skipped...)
	} else {
		set, err = dotenv.Parse(src)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	return set, skipped, nil
}

func (a *app) reportSkipped(skipped []string) {
	if len(skipped) > 0 {
		fmt.Fprint(a.err, tr.ImportSkipped.Sprintf(len(skipped), strings.Join(skipped, ", ")))
	}
}

func (a *app) confirmFlags(cmd *cobra.Command, yes *bool) *cobra.Command {
	cmd.Flags().BoolVarP(yes, "yes", "y", false, tr.FlagYes.String())
	return a.jsonFlag(cmd)
}

// isProd follows the mark the team gave the environment. A server that does not
// have it yet goes by the name: prd, prod, production...
func isProd(t api.Env) bool {
	if t.Production != nil {
		return *t.Production
	}
	return strings.HasPrefix(t.Name, "prd") || strings.HasPrefix(t.Name, "prod")
}

// confirm protects against a mistake by whoever operates the terminal. Whoever
// is not allowed to change is still blocked by the API.
func (a *app) confirm(cmd *cobra.Command, c *api.Client, t api.Env, set map[string]string, del []string) error {
	ok, err := a.confirmed(cmd, c, t, set, del)
	if err == nil && !ok {
		err = tr.CancelledNothingChanged.Errorf()
	}
	return err
}

// confirmed tells whether the person agreed. The error is for when there is
// nobody to ask.
func (a *app) confirmed(cmd *cobra.Command, c *api.Client, t api.Env, set map[string]string, del []string) (bool, error) {
	// A linked folder has only the id: the name and the mark come from the server.
	// Without an answer there is no telling whether it is production, so nothing is written.
	if t.Project == "" {
		ps, err := c.Projects(cmd.Context())
		if err != nil {
			return false, err
		}
		t.Project = t.ProjectID
		for _, p := range ps {
			if p.ID == t.ProjectID {
				t.Project, t.Production = p.Slug, p.IsProduction(t.Name)
			}
		}
	}
	prompt, required, names := tr.ConfirmSetPrompt, tr.ConfirmSetRequired, slices.Sorted(maps.Keys(set))
	if len(del) > 0 {
		prompt, required, names = tr.ConfirmDeletePrompt, tr.ConfirmDeleteRequired, del
	} else if !isProd(t) {
		return true, nil
	}
	list := strings.Join(names, ", ")
	if len(names) > 8 {
		list = tr.AndMore.Sprintf(strings.Join(names[:8], ", "), len(names)-8)
	}
	if a.json || !a.interactive() {
		return false, required.Errorf(list, t.Project, t.Name)
	}
	return a.ask(prompt.Sprintf(list, t.Project, t.Name), false), nil
}

// ask reads a yes or no; Enter gives the default.
func (a *app) ask(prompt string, def bool) bool {
	fmt.Fprint(a.err, prompt)
	line, err := a.in.ReadString('\n')
	answer := strings.ToLower(strings.TrimSpace(line))
	if answer == "" {
		return def && err == nil // closed input is not an Enter
	}
	yes := []string{"y", "yes"}
	if i18n.Current() == i18n.PT {
		yes = append(yes, "s", "sim")
	}
	return slices.Contains(yes, answer)
}

// update applies the change and reports it; extra goes into the --json document.
func (a *app) update(cmd *cobra.Command, set map[string]string, del []string, yes bool, extra map[string]any) error {
	c, t, err := a.connect(cmd.Context())
	if err != nil {
		return err
	}
	if !yes {
		if err := a.confirm(cmd, c, t, set, del); err != nil {
			return err
		}
	}
	ch, err := c.Update(cmd.Context(), t, set, del)
	if err != nil {
		return err
	}
	if a.json {
		doc := map[string]any{
			"project_id": t.ProjectID, "environment": t.Name,
			"changed": append([]string{}, ch.Changed...), "deleted": append([]string{}, ch.Deleted...),
		}
		maps.Copy(doc, extra)
		defer a.printJSON(doc)
	}
	a.reportChanges(t.Name, ch)
	return nil
}

func (a *app) reportChanges(env string, ch api.Changes) {
	if len(ch.Changed) > 0 {
		fmt.Fprint(a.err, tr.Changed.Sprintf(env, strings.Join(ch.Changed, ", ")))
	}
	if len(ch.Deleted) > 0 {
		fmt.Fprint(a.err, tr.Deleted.Sprintf(env, strings.Join(ch.Deleted, ", ")))
	}
	if len(ch.Changed)+len(ch.Deleted) == 0 {
		fmt.Fprintln(a.err, tr.NothingChanged)
	}
}

func (a *app) downloadCmd() *cobra.Command {
	var format, output string
	var nested bool
	cmd := &cobra.Command{
		Use: "download", Short: tr.DownloadShort.String(), Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !slices.Contains(formats, format) {
				return tr.BadFormat.Errorf(strings.Join(formats, ", "))
			}
			if nested && !nestable(format) {
				return tr.NestedFormat.Errorf()
			}
			vars, err := a.values(cmd.Context())
			if err != nil {
				return err
			}
			text, err := render(format, vars, nested)
			if err != nil {
				return err
			}
			if output == "" {
				_, err = io.WriteString(a.out, text)
				return err
			}
			if err := writePrivate(output, text); err != nil {
				return err
			}
			fmt.Fprint(a.err, tr.Downloaded.Sprintf(len(vars), output))
			return nil
		},
	}
	cmd.Flags().StringVarP(&format, "format", "f", "env", strings.Join(formats, ", "))
	cmd.Flags().StringVarP(&output, "output", "o", "", tr.FlagOutput.String())
	cmd.Flags().BoolVar(&nested, "nested", false, tr.FlagNested.String())
	return cmd
}

// writePrivate ensures 0600 even when the file already existed with wider permissions.
func writePrivate(path, text string) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".johnnycat-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

var formats = []string{"env", "docker", "json", "yaml"}

// nestable says whether --nested can be used with the format, which is known
// before any value is read.
func nestable(format string) bool { return format == "json" || format == "yaml" }

// nest splits each name at "__" and builds the structure that results, the way
// back from the import of a nested JSON. Every value stays text. A name with an
// empty part ("__X", "A____B") is not split. A name that is both a value and
// the start of another has no place in the structure and is refused.
func nest(vars map[string]string) (map[string]any, error) {
	root := map[string]any{}
	leaf := map[string]string{}  // path of a value -> its name
	owner := map[string]string{} // path of an object -> the first name inside it
	for _, name := range slices.Sorted(maps.Keys(vars)) {
		parts := strings.Split(name, "__")
		if slices.Contains(parts, "") {
			parts = []string{name}
		}
		node, path := root, ""
		for i, part := range parts {
			path += "\x00" + part
			if i == len(parts)-1 {
				if other, taken := owner[path]; taken {
					return nil, tr.NestedConflict.Errorf(name, other)
				}
				node[part], leaf[path] = vars[name], name
				break
			}
			if other, taken := leaf[path]; taken {
				return nil, tr.NestedConflict.Errorf(other, name)
			}
			next, ok := node[part].(map[string]any)
			if !ok {
				next = map[string]any{}
				node[part], owner[path] = next, name
			}
			node = next
		}
	}
	return root, nil
}

func render(format string, vars map[string]string, nested bool) (string, error) {
	var doc any = vars
	if nested {
		tree, err := nest(vars)
		if err != nil {
			return "", err
		}
		doc = tree
	}
	switch format {
	case "json":
		var b strings.Builder
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false) // keeps & < > readable in URLs
		enc.SetIndent("", "  ")
		err := enc.Encode(doc)
		return b.String(), err
	case "yaml":
		b, err := yaml.Marshal(doc)
		return string(b), err
	case "docker":
		// `docker --env-file` does not understand quotes or multi-line values.
		var b strings.Builder
		for _, k := range slices.Sorted(maps.Keys(vars)) {
			if strings.ContainsAny(vars[k], "\r\n") {
				return "", tr.DockerLineBreak.Errorf(k)
			}
			fmt.Fprintf(&b, "%s=%s\n", k, vars[k])
		}
		return b.String(), nil
	}
	return dotenv.Format(vars), nil
}
