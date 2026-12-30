package cli

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/guilhermevini/johnnycat-cli/internal/api"
)

const projectFile = ".johnnycat.yaml"

// The file never sets the API address: a malicious repository could use it to
// receive your token.
type projectConfig struct {
	Project     string `yaml:"project"`
	Environment string `yaml:"environment"`
}

func writeProject(p api.Project, env string) error {
	b, err := yaml.Marshal(projectConfig{p.ID, env})
	if err != nil {
		return err
	}
	head := tr.ProjectFileHeader.Sprintf(p.Slug)
	return os.WriteFile(projectFile, append([]byte(head), b...), 0o644)
}

// readProject looks for the file in the current folder and in the ones above it.
func readProject() (c projectConfig, err error) {
	dir, err := os.Getwd()
	if err != nil {
		return c, err
	}
	for {
		p := filepath.Join(dir, projectFile)
		b, err := os.ReadFile(p)
		if err == nil {
			if err := yaml.Unmarshal(b, &c); err != nil {
				return c, fmt.Errorf("%s: %w", p, err)
			}
			return c, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return c, err
		}
		up := filepath.Dir(dir)
		if up == dir {
			return c, nil
		}
		dir = up
	}
}

func findProject(ps []api.Project, ref string) (api.Project, error) {
	var found []api.Project
	for _, p := range ps {
		if p.ID == ref {
			return p, nil
		}
		if p.Slug == ref {
			found = append(found, p)
		}
	}
	switch len(found) {
	case 0:
		return api.Project{}, tr.ProjectNotFound.Errorf(ref)
	case 1:
		return found[0], nil
	}
	return api.Project{}, tr.ProjectAmbiguous.Errorf(ref)
}

// target decides which environment to work on: flags, variables, .johnnycat.yaml.
// A service token already determines its own, and asking for another is an error.
func (a *app) target(ctx context.Context, c *api.Client) (api.Env, error) {
	project := first(a.project, os.Getenv("JOHNNYCAT_PROJECT"))
	env := first(a.env, os.Getenv("JOHNNYCAT_ENV"))
	if a.source != "login" {
		me, err := c.Me(ctx)
		if err != nil {
			return api.Env{}, err
		}
		if me.Type == "service" {
			if (project != "" && project != me.Project && project != me.ProjectID) || (env != "" && env != me.Environment) {
				return api.Env{}, tr.TokenScope.Errorf(me.Project, me.Environment)
			}
			return api.Env{ProjectID: me.ProjectID, Name: me.Environment, Project: me.Project, Production: me.Production}, nil
		}
	}
	file, err := readProject()
	if err != nil {
		return api.Env{}, err
	}
	env = first(env, file.Environment)
	if project == "" {
		if file.Project == "" || env == "" {
			return api.Env{}, tr.NoProject.Errorf()
		}
		return api.Env{ProjectID: file.Project, Name: env}, nil
	}
	if env == "" {
		return api.Env{}, tr.NeedEnv.Errorf()
	}
	ps, err := c.Projects(ctx)
	if err != nil {
		return api.Env{}, err
	}
	p, err := findProject(ps, project)
	return api.Env{ProjectID: p.ID, Name: env, Project: p.Slug, Production: p.IsProduction(env)}, err
}

func (a *app) connect(ctx context.Context) (*api.Client, api.Env, error) {
	c, err := a.client()
	if err != nil {
		return nil, api.Env{}, err
	}
	t, err := a.target(ctx, c)
	return c, t, err
}

func (a *app) values(ctx context.Context) (map[string]string, error) {
	c, err := a.client()
	if err != nil {
		return nil, err
	}
	return a.fetch(ctx, c)
}

func (a *app) fetch(ctx context.Context, c *api.Client) (map[string]string, error) {
	t, err := a.target(ctx, c)
	if err != nil {
		return nil, err
	}
	list, err := c.Secrets(ctx, t, true)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(list))
	for _, s := range list {
		out[s.Name] = s.Value
	}
	return out, nil
}
