// Package cli define os comandos do johnnycat.
package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/guilhermevini/johnnycat-cli/internal/api"
	"github.com/guilhermevini/johnnycat-cli/internal/creds"
)

// Preenchidos no build com -ldflags -X.
var (
	Version     = "dev"
	DefaultHost = "http://localhost:8080"
)

type exitCode int

func (e exitCode) Error() string { return "código de saída " + strconv.Itoa(int(e)) }

type app struct {
	host, project, env string
	in                 *bufio.Reader
	out, err           io.Writer
	json               bool
	tty                func() bool // nil: pergunta ao sistema
}

// interactive diz se há uma pessoa no terminal para responder.
func (a *app) interactive() bool {
	if a.tty != nil {
		return a.tty()
	}
	return term.IsTerminal(int(os.Stdin.Fd()))
}

func (a *app) jsonFlag(cmd *cobra.Command) *cobra.Command {
	cmd.Flags().BoolVar(&a.json, "json", false, "escreve o resultado em JSON")
	return cmd
}

func (a *app) printJSON(v any) error {
	enc := json.NewEncoder(a.out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func Main() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	err := newRoot(&app{in: bufio.NewReader(os.Stdin), out: os.Stdout, err: os.Stderr}).ExecuteContext(ctx)
	if err == nil {
		return 0
	}
	var code exitCode
	if errors.As(err, &code) {
		return int(code)
	}
	fmt.Fprintln(os.Stderr, "erro:", err)
	var ae *api.Error
	if errors.As(err, &ae) && ae.Status == 401 && os.Getenv("JOHNNYCAT_TOKEN") == "" {
		fmt.Fprintln(os.Stderr, "Rode `johnnycat login`.")
	}
	if ae != nil && ae.Code == "not_found" {
		fmt.Fprintln(os.Stderr, "Confira o projeto, o ambiente e o nome. `johnnycat projects` lista o que você acessa.")
	}
	return 1
}

func newRoot(a *app) *cobra.Command {
	root := &cobra.Command{
		Use: "johnnycat", Short: "Secrets do seu time, direto no processo que precisa deles",
		Version: Version, SilenceUsage: true, SilenceErrors: true,
	}
	root.SetOut(a.out)
	root.SetErr(a.err)
	f := root.PersistentFlags()
	f.StringVar(&a.host, "host", "", "endereço da API (ou JOHNNYCAT_HOST)")
	f.StringVarP(&a.project, "project", "p", "", "projeto, por nome ou id (ou JOHNNYCAT_PROJECT)")
	f.StringVarP(&a.env, "env", "e", "", "ambiente (ou JOHNNYCAT_ENV)")
	root.AddCommand(a.loginCmd(), a.logoutCmd(), a.whoamiCmd(), a.projectsCmd(), a.setupCmd(), a.runCmd(), a.secretsCmd())
	return root
}

func first(vs ...string) string {
	for _, v := range vs {
		if v != "" {
			return v
		}
	}
	return ""
}

func (a *app) hostname() string {
	return strings.TrimRight(first(a.host, os.Getenv("JOHNNYCAT_HOST"), creds.Host(), DefaultHost), "/")
}

func (a *app) client() (*api.Client, error) {
	host := a.hostname()
	token := first(os.Getenv("JOHNNYCAT_TOKEN"), creds.Token(host))
	if token == "" {
		return nil, fmt.Errorf("você não entrou em %s; rode `johnnycat login` ou defina JOHNNYCAT_TOKEN", host)
	}
	return api.New(host, token, Version)
}

func (a *app) loginCmd() *cobra.Command {
	return &cobra.Command{
		Use: "login", Short: "Entra pelo navegador", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, host := cmd.Context(), a.hostname()
			c, err := api.New(host, "", Version)
			if err != nil {
				return err
			}
			name, _ := os.Hostname()
			d, err := c.StartDevice(ctx, name)
			if err != nil {
				return err
			}
			fmt.Fprintf(a.err, "Confira se o navegador mostra o código %s e aprove:\n%s\n\n", d.UserCode, d.VerificationURI)
			if strings.HasPrefix(d.VerificationURI, "https://") || strings.HasPrefix(d.VerificationURI, "http://") {
				openBrowser(d.VerificationURI)
			}
			tick := time.NewTicker(time.Duration(max(d.Interval, 1)) * time.Second)
			defer tick.Stop()
			deadline := time.Now().Add(time.Duration(d.ExpiresIn) * time.Second)
			for {
				select {
				case <-ctx.Done():
					return errors.New("login cancelado")
				case <-tick.C:
				}
				token, err := c.PollDevice(ctx, d.DeviceCode)
				var ae *api.Error
				isAPI := errors.As(err, &ae)
				if isAPI && ae.Code == "authorization_pending" {
					continue
				}
				// Uma queda de rede não invalida o código: tenta até ele expirar.
				if err != nil && !isAPI && ctx.Err() == nil && time.Now().Before(deadline) {
					continue
				}
				if err != nil {
					return err
				}
				inKeyring, err := creds.Save(host, token)
				if err != nil {
					return err
				}
				if !inKeyring {
					fmt.Fprintln(a.err, "Aviso: sem cofre do sistema disponível; o token ficou em um arquivo que só o seu usuário lê.")
				}
				c.Token = token
				me, err := c.Me(ctx)
				if err != nil {
					return err
				}
				fmt.Fprintf(a.err, "Pronto, você entrou como %s.\n", me.Email)
				return nil
			}
		},
	}
}

func openBrowser(url string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", url)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		c = exec.Command("xdg-open", url)
	}
	if c.Start() == nil {
		go c.Wait()
	}
}

func (a *app) logoutCmd() *cobra.Command {
	return &cobra.Command{
		Use: "logout", Short: "Revoga o token e o apaga desta máquina", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			host := a.hostname()
			token := creds.Token(host)
			if token == "" {
				fmt.Fprintln(a.err, "Você já não estava conectado.")
				return nil
			}
			c, err := api.New(host, token, Version)
			if err != nil {
				return err
			}
			remote := c.Logout(cmd.Context())
			if err := creds.Delete(host); err != nil {
				return err
			}
			var ae *api.Error
			if remote != nil && !(errors.As(remote, &ae) && ae.Status == 401) {
				return fmt.Errorf("token apagado desta máquina, mas não revogado no servidor: %w", remote)
			}
			fmt.Fprintln(a.err, "Você saiu.")
			return nil
		},
	}
}

func (a *app) whoamiCmd() *cobra.Command {
	return a.jsonFlag(&cobra.Command{
		Use: "whoami", Short: "Mostra a conta ou o token em uso", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := a.client()
			if err != nil {
				return err
			}
			me, err := c.Me(cmd.Context())
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(struct {
					api.Me
					Host string `json:"host"`
				}{me, c.Host})
			}
			if me.Type == "service" {
				fmt.Fprintf(a.out, "service token %q em %s/%s (%s)\n", me.Name, me.Project, me.Environment, c.Host)
			} else {
				fmt.Fprintf(a.out, "%s <%s> (%s)\n", me.Name, me.Email, c.Host)
			}
			return nil
		},
	})
}

func (a *app) projectsCmd() *cobra.Command {
	return a.jsonFlag(&cobra.Command{
		Use: "projects", Short: "Lista os projetos e seus ambientes", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := a.client()
			if err != nil {
				return err
			}
			ps, err := c.Projects(cmd.Context())
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(map[string]any{"projects": append([]api.Project{}, ps...)})
			}
			rows := [][]string{{"PROJETO", "WORKSPACE", "AMBIENTES", "ID"}}
			for _, p := range ps {
				rows = append(rows, []string{p.Slug, p.WorkspaceName, strings.Join(p.Environments, ", "), p.ID})
			}
			return a.table(rows)
		},
	})
}

func (a *app) setupCmd() *cobra.Command {
	return &cobra.Command{
		Use: "setup", Short: "Liga esta pasta a um projeto e ambiente",
		Long: "Grava " + projectFile + " na pasta atual. O arquivo não tem secrets e pode ir para o Git.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := a.client()
			if err != nil {
				return err
			}
			ps, err := c.Projects(cmd.Context())
			if err != nil {
				return err
			}
			if len(ps) == 0 {
				return errors.New("nenhum projeto ainda; crie um no painel: " + c.Host)
			}
			var p api.Project
			if a.project != "" {
				if p, err = findProject(ps, a.project); err != nil {
					return err
				}
			} else {
				labels := make([]string, len(ps))
				for i, p := range ps {
					labels[i] = p.Slug + " (" + p.WorkspaceName + ")"
				}
				i, err := a.choose("Projeto", labels)
				if err != nil {
					return err
				}
				p = ps[i]
			}
			env := a.env
			if env == "" {
				i, err := a.choose("Ambiente", p.Environments)
				if err != nil {
					return err
				}
				env = p.Environments[i]
			} else if !slices.Contains(p.Environments, env) {
				return fmt.Errorf("%s não tem o ambiente %q (existem: %s)", p.Slug, env, strings.Join(p.Environments, ", "))
			}
			if err := writeProject(p, env); err != nil {
				return err
			}
			fmt.Fprintf(a.err, "%s criado: %s/%s\n", projectFile, p.Slug, env)
			return nil
		},
	}
}

// choose mostra uma lista numerada; com um só item, responde sozinha.
func (a *app) choose(label string, items []string) (int, error) {
	if len(items) == 0 {
		return 0, fmt.Errorf("%s: nada para escolher", label)
	}
	if len(items) == 1 {
		return 0, nil
	}
	if !a.interactive() {
		return 0, errors.New("sem terminal interativo: informe --project e --env")
	}
	for i, it := range items {
		fmt.Fprintf(a.err, "%3d  %s\n", i+1, it)
	}
	for {
		fmt.Fprintf(a.err, "%s [1-%d]: ", label, len(items))
		line, err := a.in.ReadString('\n')
		if err != nil {
			return 0, errors.New("cancelado")
		}
		if n, err := strconv.Atoi(strings.TrimSpace(line)); err == nil && n >= 1 && n <= len(items) {
			return n - 1, nil
		}
	}
}

func (a *app) runCmd() *cobra.Command {
	var command string
	var preserve bool
	cmd := &cobra.Command{
		Use: "run [flags] -- comando [args...]", Short: "Roda um comando com os secrets no ambiente",
		Example: "  johnnycat run -- npm start\n  johnnycat run -e prd -- ./migrate up\n  johnnycat run --command 'echo $API_URL | wc -c'",
		RunE: func(cmd *cobra.Command, args []string) error {
			if (command == "") == (len(args) == 0) {
				return errors.New("informe um comando depois de `--` ou use --command, mas não os dois")
			}
			vars, err := a.values(cmd.Context())
			if err != nil {
				return err
			}
			if command != "" {
				args = shell(command)
			}
			return execute(args, mergeEnv(os.Environ(), vars, preserve))
		},
	}
	cmd.Flags().StringVar(&command, "command", "", "linha de comando para o shell, com pipes e variáveis")
	cmd.Flags().BoolVar(&preserve, "preserve-env", false, "mantém o valor já definido no ambiente quando houver conflito")
	cmd.Flags().SetInterspersed(false)
	return cmd
}

func mergeEnv(base []string, vars map[string]string, preserve bool) []string {
	out := make([]string, 0, len(base)+len(vars))
	set := map[string]bool{}
	for _, kv := range base {
		k, _, _ := strings.Cut(kv, "=")
		if _, clash := vars[k]; clash && !preserve {
			continue
		}
		set[k] = true
		out = append(out, kv)
	}
	for k, v := range vars {
		if !set[k] {
			out = append(out, k+"="+v)
		}
	}
	return out
}
