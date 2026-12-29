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

// O arquivo nunca define o endereço da API: um repositório malicioso poderia
// usá-lo para receber o seu token.
type projectConfig struct {
	Project     string `yaml:"project"`
	Environment string `yaml:"environment"`
}

func writeProject(p api.Project, env string) error {
	b, err := yaml.Marshal(projectConfig{p.ID, env})
	if err != nil {
		return err
	}
	head := fmt.Sprintf("# johnnycat: projeto %s\n", p.Slug)
	return os.WriteFile(projectFile, append([]byte(head), b...), 0o644)
}

// readProject procura o arquivo na pasta atual e nas de cima.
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
		return api.Project{}, fmt.Errorf("projeto %q não encontrado", ref)
	case 1:
		return found[0], nil
	}
	return api.Project{}, fmt.Errorf("mais de um workspace tem o projeto %q; use o id que aparece em `johnnycat projects`", ref)
}

// target decide em qual ambiente trabalhar: flags, variáveis, .johnnycat.yaml.
// Um service token já determina o seu, e pedir outro é erro.
func (a *app) target(ctx context.Context, c *api.Client) (api.Env, error) {
	project := first(a.project, os.Getenv("JOHNNYCAT_PROJECT"))
	env := first(a.env, os.Getenv("JOHNNYCAT_ENV"))
	if os.Getenv("JOHNNYCAT_TOKEN") != "" {
		me, err := c.Me(ctx)
		if err != nil {
			return api.Env{}, err
		}
		if me.Type == "service" {
			if (project != "" && project != me.Project && project != me.ProjectID) || (env != "" && env != me.Environment) {
				return api.Env{}, fmt.Errorf("o token em JOHNNYCAT_TOKEN só vale para %s/%s", me.Project, me.Environment)
			}
			return api.Env{ProjectID: me.ProjectID, Name: me.Environment, Project: me.Project}, nil
		}
	}
	file, err := readProject()
	if err != nil {
		return api.Env{}, err
	}
	env = first(env, file.Environment)
	if project == "" {
		if file.Project == "" || env == "" {
			return api.Env{}, errors.New("nenhum projeto definido; rode `johnnycat setup` ou informe --project e --env")
		}
		return api.Env{ProjectID: file.Project, Name: env}, nil
	}
	if env == "" {
		return api.Env{}, errors.New("informe o ambiente com --env")
	}
	ps, err := c.Projects(ctx)
	if err != nil {
		return api.Env{}, err
	}
	p, err := findProject(ps, project)
	return api.Env{ProjectID: p.ID, Name: env, Project: p.Slug}, err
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
	c, t, err := a.connect(ctx)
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
