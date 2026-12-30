package cli

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/guilhermevini/johnnycat-cli/internal/api"
)

const (
	envFile    = ".env"
	ignoreFile = ".gitignore"
)

// initResult is the --json document of init.
type initResult struct {
	ProjectID        string   `json:"project_id"`
	Project          string   `json:"project"`
	Environment      string   `json:"environment"`
	File             string   `json:"file,omitempty"`
	Imported         []string `json:"imported"`
	Skipped          []string `json:"skipped,omitempty"`
	GitignoreChanged bool     `json:"gitignore_changed"`
	GitTracked       bool     `json:"git_tracked"`
	FileInPlace      bool     `json:"file_in_place"`
}

// initCmd is setup followed by optional steps, each with its own question:
// import, .gitignore, delete. When a step fails or the person says no, the
// earlier ones stay done.
func (a *app) initCmd() *cobra.Command {
	var yes bool
	var from string
	cmd := &cobra.Command{
		Use: "init", Short: tr.InitShort.String(), Long: tr.InitLong.String(),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			file := first(from, envFile)
			asking := a.interactive() && !a.json

			cfg, err := readProject()
			if err != nil {
				return err
			}
			linked := a.project == "" && a.env == "" && cfg.Project != "" && cfg.Environment != ""
			if !asking {
				var missing []string
				if !linked && a.project == "" {
					missing = append(missing, "--project")
				}
				if !linked && a.env == "" {
					missing = append(missing, "--env")
				}
				if !yes {
					missing = append(missing, "--yes")
				}
				if len(missing) > 0 {
					return tr.InitNeedFlags.Errorf(strings.Join(missing, ", "))
				}
			}
			// A wrong --from stops here, before anything is changed.
			src, err := os.ReadFile(file)
			found := err == nil
			if err != nil && (from != "" || !errors.Is(err, fs.ErrNotExist)) {
				return err
			}

			c, err := a.client()
			if err != nil {
				return err
			}
			ps, err := c.Projects(ctx)
			if err != nil {
				return err
			}
			var p api.Project
			var env string
			if linked {
				if p, err = findProject(ps, cfg.Project); err != nil {
					return err
				}
				env = cfg.Environment
				if err := hasEnvironment(p, env); err != nil {
					return err
				}
				fmt.Fprint(a.err, tr.InitLinked.Sprintf(projectFile, p.Slug, env))
			} else {
				if p, env, err = a.pick(c.Host, ps); err != nil {
					return err
				}
				if err := a.link(p, env); err != nil {
					return err
				}
			}
			res := initResult{ProjectID: p.ID, Project: p.Slug, Environment: env, Imported: []string{}}
			if !found {
				fmt.Fprint(a.err, tr.InitNoFile.Sprintf(file))
				return a.initDone(res)
			}
			res.File, res.FileInPlace = file, true

			set, skipped, err := parseVars(file, string(src), "")
			if err != nil {
				return err
			}
			imported := false
			if len(set) == 0 {
				fmt.Fprintln(a.err, tr.ImportEmpty.Sprintf(file))
			} else {
				t := api.Env{ProjectID: p.ID, Name: env, Project: p.Slug, Production: p.IsProduction(env)}
				ok := yes
				if !ok && isProd(t) {
					// In production the usual confirmation, with the names, is the question.
					if ok, err = a.confirmed(cmd, c, t, set, nil); err != nil {
						return err
					}
				} else if !ok {
					ok = a.ask(tr.InitImportPrompt.Sprintf(len(set), file, p.Slug, env), true)
				}
				if !ok {
					fmt.Fprint(a.err, tr.InitImportLater.Sprintf(file))
				} else {
					ch, err := c.Update(ctx, t, set, nil)
					if err != nil {
						return err
					}
					imported = true
					res.Imported, res.Skipped = slices.Sorted(maps.Keys(set)), skipped
					a.reportChanges(env, ch)
					a.reportSkipped(skipped)
				}
			}

			if tracked, ignored, ok := gitState(ctx, file); ok && tracked {
				res.GitTracked = true
				fmt.Fprint(a.err, tr.InitTracked.Sprintf(file, file))
			} else if line := filepath.ToSlash(filepath.Clean(file)); ok && !ignored && filepath.IsLocal(file) {
				// A file outside this folder cannot be named in this .gitignore.
				if yes || a.ask(tr.InitIgnorePrompt.Sprintf(file), true) {
					if res.GitignoreChanged, err = appendIgnore(line); err != nil {
						return err
					}
					if res.GitignoreChanged {
						fmt.Fprint(a.err, tr.InitIgnored.Sprintf(line))
					}
				}
			}

			// --yes never answers this one.
			if imported && asking {
				if a.ask(tr.InitDeletePrompt.Sprintf(file), false) {
					if err := os.Remove(file); err != nil {
						return err
					}
					res.FileInPlace = false
					fmt.Fprint(a.err, tr.InitDeleted.Sprintf(file))
				}
			} else if imported {
				fmt.Fprint(a.err, tr.InitDeleteHint.Sprintf(file, file))
			}
			return a.initDone(res)
		},
	}
	cmd.Flags().StringVar(&from, "from", "", tr.FlagFrom.String())
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, tr.FlagInitYes.String())
	return a.jsonFlag(cmd)
}

func (a *app) initDone(res initResult) error {
	fmt.Fprint(a.err, tr.InitNext)
	if a.json {
		return a.printJSON(res)
	}
	return nil
}

// gitState tells how Git sees the file. ok is false without git, outside a
// work tree or when Git cannot answer: the step is then skipped in silence.
func gitState(ctx context.Context, file string) (tracked, ignored, ok bool) {
	if _, err := exec.LookPath("git"); err != nil {
		return
	}
	out, err := exec.CommandContext(ctx, "git", "rev-parse", "--is-inside-work-tree").Output()
	if err != nil || strings.TrimSpace(string(out)) != "true" {
		return
	}
	if exec.CommandContext(ctx, "git", "ls-files", "--error-unmatch", "--", file).Run() == nil {
		return true, false, true
	}
	err = exec.CommandContext(ctx, "git", "check-ignore", "-q", "--", file).Run()
	var exit *exec.ExitError
	if err == nil {
		return false, true, true
	}
	// 1 means not ignored; anything else is a problem with the repository.
	return false, false, errors.As(err, &exit) && exit.ExitCode() == 1
}

// appendIgnore adds the line to .gitignore in the current folder, unless it is
// already there. It creates the file when missing.
func appendIgnore(line string) (changed bool, err error) {
	b, err := os.ReadFile(ignoreFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	for l := range strings.SplitSeq(string(b), "\n") {
		if strings.TrimRight(l, "\r") == line {
			return false, nil
		}
	}
	add := line + "\n"
	if len(b) > 0 && b[len(b)-1] != '\n' {
		add = "\n" + add
	}
	f, err := os.OpenFile(ignoreFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return false, err
	}
	if _, err := f.WriteString(add); err != nil {
		f.Close()
		return false, err
	}
	return true, f.Close()
}
