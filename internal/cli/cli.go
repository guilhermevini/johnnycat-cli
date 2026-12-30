// Package cli defines the johnnycat commands.
package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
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
	"github.com/guilhermevini/johnnycat-cli/internal/i18n"
)

// Filled in at build time with -ldflags -X.
var (
	Version     = "dev"
	DefaultHost = "http://localhost:8080"
)

type exitCode int

// tr has the texts in both languages; the language in use is chosen in newRoot.
var tr = &i18n.T

func (e exitCode) Error() string { return tr.ExitCode.Sprintf(int(e)) }

type app struct {
	host, project, env string
	in                 *bufio.Reader
	out, err           io.Writer
	json               bool
	tty                func() bool // nil: asks the system
	source             string      // where the token in use came from: env, oidc, folder or login
}

// here is the current folder with links resolved, so that the same folder is
// always found whatever path led to it.
func here() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		return real
	}
	return dir
}

// interactive tells whether there is a person at the terminal to answer.
func (a *app) interactive() bool {
	if a.tty != nil {
		return a.tty()
	}
	return term.IsTerminal(int(os.Stdin.Fd()))
}

func (a *app) jsonFlag(cmd *cobra.Command) *cobra.Command {
	cmd.Flags().BoolVar(&a.json, "json", false, tr.FlagJSON.String())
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
	sweep()
	a := &app{in: bufio.NewReader(os.Stdin), out: os.Stdout, err: os.Stderr}
	err := newRoot(a).ExecuteContext(ctx)
	if err == nil {
		return 0
	}
	var code exitCode
	if errors.As(err, &code) {
		return int(code)
	}
	fmt.Fprintln(os.Stderr, tr.ErrorLine.Sprintf(err))
	var ae *api.Error
	if errors.As(err, &ae) && ae.Status == 401 {
		switch a.source {
		case "folder":
			fmt.Fprintln(os.Stderr, tr.HintFolderToken)
		case "env", "oidc":
		default:
			fmt.Fprintln(os.Stderr, tr.HintLogin)
		}
	}
	if ae != nil && ae.Code == "not_found" {
		fmt.Fprintln(os.Stderr, tr.HintNotFound)
	}
	return 1
}

// newRoot chooses the language before building the commands: the descriptions
// are created already translated.
func newRoot(a *app) *cobra.Command {
	i18n.Set(i18n.Detect())
	root := &cobra.Command{
		Use: "johnnycat", Short: tr.RootShort.String(),
		Version: Version, SilenceUsage: true, SilenceErrors: true,
	}
	root.SetOut(a.out)
	root.SetErr(a.err)
	f := root.PersistentFlags()
	f.StringVar(&a.host, "host", "", tr.FlagHost.String())
	f.StringVarP(&a.project, "project", "p", "", tr.FlagProject.String())
	f.StringVarP(&a.env, "env", "e", "", tr.FlagEnv.String())
	root.AddCommand(a.loginCmd(), a.logoutCmd(), a.whoamiCmd(), a.projectsCmd(), a.tokensCmd(), a.setupCmd(), a.initCmd(), a.runCmd(), a.secretsCmd(), a.updateCmd())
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
	_, folderHost, _ := creds.Folder(here())
	return strings.TrimRight(first(a.host, os.Getenv("JOHNNYCAT_HOST"), folderHost, creds.Host(), DefaultHost), "/")
}

// client chooses the token: the variable, then the trust rule of a GitHub
// Actions run, then the service token stored for this folder, then the login.
// A stored token is only ever sent to the address it was stored for.
func (a *app) client() (*api.Client, error) {
	host := a.hostname()
	token, source := os.Getenv("JOHNNYCAT_TOKEN"), "env"
	if identity := os.Getenv("JOHNNYCAT_IDENTITY"); token == "" && identity != "" {
		t, err := oidcToken(host, identity)
		if err != nil {
			return nil, err
		}
		token, source = t, "oidc"
	}
	if token == "" {
		if _, folderHost, t := creds.Folder(here()); t != "" && strings.TrimRight(folderHost, "/") == host {
			token, source = t, "folder"
		}
	}
	if token == "" {
		token, source = creds.Token(host), "login"
	}
	if token == "" {
		return nil, tr.NotSignedIn.Errorf(host)
	}
	a.source = source
	return api.New(host, token, Version)
}

func (a *app) loginCmd() *cobra.Command {
	return &cobra.Command{
		Use: "login", Short: tr.LoginShort.String(), Args: cobra.NoArgs,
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
			fmt.Fprint(a.err, tr.LoginApprove.Sprintf(d.UserCode, d.VerificationURI))
			if strings.HasPrefix(d.VerificationURI, "https://") || strings.HasPrefix(d.VerificationURI, "http://") {
				openBrowser(d.VerificationURI)
			}
			tick := time.NewTicker(time.Duration(max(d.Interval, 1)) * time.Second)
			defer tick.Stop()
			deadline := time.Now().Add(time.Duration(d.ExpiresIn) * time.Second)
			for {
				select {
				case <-ctx.Done():
					return tr.LoginCancelled.Errorf()
				case <-tick.C:
				}
				token, err := c.PollDevice(ctx, d.DeviceCode)
				var ae *api.Error
				isAPI := errors.As(err, &ae)
				if isAPI && ae.Code == "authorization_pending" {
					continue
				}
				// A network failure does not invalidate the code: keep trying until it expires.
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
					fmt.Fprintln(a.err, tr.LoginNoKeyring)
				}
				c.Token = token
				me, err := c.Me(ctx)
				if err != nil {
					return err
				}
				fmt.Fprint(a.err, tr.LoginDone.Sprintf(me.Email))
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
		Use: "logout", Short: tr.LogoutShort.String(), Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			// A service token stored for this folder goes first. It is not revoked:
			// that is done in the dashboard, by who created it.
			dir, _, _ := creds.Folder(here())
			if dir != "" {
				if err := creds.DeleteFolder(dir); err != nil {
					return err
				}
				fmt.Fprintln(a.err, tr.LogoutFolder.Sprintf(dir))
			}
			host := a.hostname()
			token := creds.Token(host)
			if token == "" {
				if dir == "" {
					fmt.Fprintln(a.err, tr.LogoutNotSignedIn)
				}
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
				return tr.LogoutNotRevoked.Errorf(remote)
			}
			fmt.Fprintln(a.err, tr.LogoutDone)
			return nil
		},
	}
}

func (a *app) whoamiCmd() *cobra.Command {
	return a.jsonFlag(&cobra.Command{
		Use: "whoami", Short: tr.WhoamiShort.String(), Args: cobra.NoArgs,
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
					Host        string `json:"host"`
					TokenSource string `json:"token_source"`
				}{me, c.Host, a.source})
			}
			defer func() {
				switch a.source {
				case "env":
					fmt.Fprintln(a.err, tr.WhoamiFromEnv)
				case "oidc":
					fmt.Fprintln(a.err, tr.WhoamiFromOIDC)
				case "folder":
					dir, _, _ := creds.Folder(here())
					fmt.Fprintln(a.err, tr.WhoamiFromFolder.Sprintf(dir))
				}
			}()
			if me.Type == "service" {
				fmt.Fprint(a.out, tr.WhoamiService.Sprintf(me.Name, me.Project, me.Environment, c.Host))
				if me.ExpiresAt != nil {
					// Whole days left, rounded down: "0 days" is a token in its last day.
					fmt.Fprint(a.out, tr.WhoamiExpires.Sprintf(me.ExpiresAt.Local().Format("2006-01-02"), int(time.Until(*me.ExpiresAt).Hours()/24)))
				}
			} else {
				fmt.Fprintf(a.out, "%s <%s> (%s)\n", me.Name, me.Email, c.Host)
			}
			return nil
		},
	})
}

func (a *app) projectsCmd() *cobra.Command {
	cmd := a.projectsListCmd()
	cmd.AddCommand(a.projectsCreateCmd())
	return cmd
}

func (a *app) projectsListCmd() *cobra.Command {
	return a.jsonFlag(&cobra.Command{
		Use: "projects", Short: tr.ProjectsShort.String(), Args: cobra.NoArgs,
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
			rows := [][]string{{tr.ColProject.String(), tr.ColWorkspace.String(), tr.ColEnvironments.String(), "ID"}}
			for _, p := range ps {
				rows = append(rows, []string{p.Slug, p.WorkspaceName, strings.Join(p.Environments, ", "), p.ID})
			}
			return a.table(rows)
		},
	})
}

func (a *app) setupCmd() *cobra.Command {
	var withToken bool
	cmd := &cobra.Command{
		Use: "setup", Short: tr.SetupShort.String(),
		Long: tr.SetupLong.Sprintf(projectFile),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if withToken {
				return a.setupToken(cmd.Context())
			}
			c, err := a.client()
			if err != nil {
				return err
			}
			ps, err := c.Projects(cmd.Context())
			if err != nil {
				return err
			}
			p, env, err := a.pick(c.Host, ps)
			if err != nil {
				return err
			}
			return a.link(p, env)
		},
	}
	cmd.Flags().BoolVar(&withToken, "token", false, tr.FlagSetupToken.String())
	return cmd
}

// setupToken stores a service token for this folder, so that a server does not
// depend on an environment variable. The token is read without being shown, or
// from standard input: as an argument it would be in `ps` and in the shell history.
func (a *app) setupToken(ctx context.Context) error {
	var token string
	if a.interactive() {
		fmt.Fprint(a.err, tr.TokenPrompt)
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(a.err)
		if err != nil {
			return err
		}
		token = string(b)
	} else {
		b, err := io.ReadAll(a.in)
		if err != nil {
			return err
		}
		token = string(b)
	}
	if token = strings.TrimSpace(token); token == "" {
		return tr.TokenEmpty.Errorf()
	}
	host := strings.TrimRight(first(a.host, os.Getenv("JOHNNYCAT_HOST"), creds.Host(), DefaultHost), "/")
	c, err := api.New(host, token, Version)
	if err != nil {
		return err
	}
	a.source = "env" // a refusal here is about the token just typed, not about a login
	me, err := c.Me(ctx)
	if err != nil {
		return err
	}
	if me.Type != "service" {
		return tr.TokenNotService.Errorf()
	}
	project := first(a.project, os.Getenv("JOHNNYCAT_PROJECT"))
	env := first(a.env, os.Getenv("JOHNNYCAT_ENV"))
	if (project != "" && project != me.Project && project != me.ProjectID) || (env != "" && env != me.Environment) {
		return tr.TokenScope.Errorf(me.Project, me.Environment)
	}
	dir := here()
	inKeyring, err := creds.SaveFolder(dir, host, token)
	if err != nil {
		return err
	}
	if err := a.link(api.Project{ID: me.ProjectID, Slug: me.Project}, me.Environment); err != nil {
		return err
	}
	fmt.Fprintln(a.err, tr.TokenStored.Sprintf(me.Name, dir))
	if !inKeyring {
		fmt.Fprintln(a.err, tr.LoginNoKeyring)
	}
	return nil
}

// pick takes the project and the environment from the flags, or asks.
func (a *app) pick(host string, ps []api.Project) (p api.Project, env string, err error) {
	if len(ps) == 0 {
		return p, "", tr.SetupNoProjects.Errorf(host)
	}
	if a.project != "" {
		if p, err = findProject(ps, a.project); err != nil {
			return p, "", err
		}
	} else {
		labels := make([]string, len(ps))
		for i, p := range ps {
			labels[i] = p.Slug + " (" + p.WorkspaceName + ")"
		}
		i, err := a.choose(tr.PromptProject.String(), labels)
		if err != nil {
			return p, "", err
		}
		p = ps[i]
	}
	if a.env == "" {
		i, err := a.choose(tr.PromptEnvironment.String(), p.Environments)
		if err != nil {
			return p, "", err
		}
		return p, p.Environments[i], nil
	}
	return p, a.env, hasEnvironment(p, a.env)
}

func hasEnvironment(p api.Project, env string) error {
	if !slices.Contains(p.Environments, env) {
		return tr.SetupNoEnvironment.Errorf(p.Slug, env, strings.Join(p.Environments, ", "))
	}
	return nil
}

// link writes .johnnycat.yaml in the current folder.
func (a *app) link(p api.Project, env string) error {
	if err := writeProject(p, env); err != nil {
		return err
	}
	fmt.Fprint(a.err, tr.SetupDone.Sprintf(projectFile, p.Slug, env))
	return nil
}

// choose shows a numbered list; with a single item, it answers by itself.
func (a *app) choose(label string, items []string) (int, error) {
	if len(items) == 0 {
		return 0, tr.ChooseEmpty.Errorf(label)
	}
	if len(items) == 1 {
		return 0, nil
	}
	if !a.interactive() {
		return 0, tr.ChooseNoTerminal.Errorf()
	}
	for i, it := range items {
		fmt.Fprintf(a.err, "%3d  %s\n", i+1, it)
	}
	for {
		fmt.Fprintf(a.err, "%s [1-%d]: ", label, len(items))
		line, err := a.in.ReadString('\n')
		if err != nil {
			return 0, tr.Cancelled.Errorf()
		}
		if n, err := strconv.Atoi(strings.TrimSpace(line)); err == nil && n >= 1 && n <= len(items) {
			return n - 1, nil
		}
	}
}

func (a *app) runCmd() *cobra.Command {
	var command, mount, mountFormat string
	var preserve, nested bool
	var fb fallbackFlags
	cmd := &cobra.Command{
		Use: tr.RunUse.String(), Short: tr.RunShort.String(), Long: tr.RunLong.String(),
		Example: tr.RunExample.String(),
		RunE: func(cmd *cobra.Command, args []string) error {
			if (command == "") == (len(args) == 0) {
				return tr.RunNeedCommand.Errorf()
			}
			if mount == "" && mountFormat != "" {
				return tr.MountFormatAlone.Errorf()
			}
			if mount == "" && nested {
				return tr.NestedAlone.Errorf()
			}
			if mount != "" {
				// Everything that can refuse comes before the values are read.
				if !canMount {
					return tr.MountUnsupported.Errorf()
				}
				if mountFormat == "" {
					mountFormat = formatOf(mount)
				}
				if !slices.Contains(formats, mountFormat) {
					return tr.BadFormat.Errorf(strings.Join(formats, ", "))
				}
				if nested && !nestable(mountFormat) {
					return tr.NestedFormat.Errorf()
				}
				if _, err := os.Lstat(mount); err == nil {
					return tr.MountExists.Errorf(mount)
				} else if !errors.Is(err, fs.ErrNotExist) {
					return err
				}
			}
			vars, err := a.runValues(cmd.Context(), fb)
			if err != nil {
				return err
			}
			if command != "" {
				args = shell(command)
			}
			if mount == "" {
				return execute(args, mergeEnv(os.Environ(), vars, preserve))
			}
			text, err := render(mountFormat, vars, nested)
			if err != nil {
				return err
			}
			// With a mounted file the values go only there, not also into the environment.
			return a.runMounted(args, os.Environ(), mount, text)
		},
	}
	fb.add(cmd)
	cmd.Flags().StringVar(&mount, "mount", "", tr.FlagMount.String())
	cmd.Flags().StringVar(&mountFormat, "mount-format", "", tr.FlagMountFormat.Sprintf(strings.Join(formats, ", ")))
	cmd.Flags().BoolVar(&nested, "nested", false, tr.FlagNested.String())
	cmd.Flags().StringVar(&command, "command", "", tr.FlagCommand.String())
	cmd.Flags().BoolVar(&preserve, "preserve-env", false, tr.FlagPreserveEnv.String())
	cmd.Flags().SetInterspersed(false)
	return cmd
}

// formatOf guesses the format of a mounted file from its name; .env is the default.
func formatOf(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		return "json"
	case ".yaml", ".yml":
		return "yaml"
	}
	return "env"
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
