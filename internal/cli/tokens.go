package cli

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/guilhermevini/johnnycat-cli/internal/api"
	"github.com/guilhermevini/johnnycat-cli/internal/creds"
)

// personClient is for what only a person does: creating projects and managing
// service tokens. The service token stored for the folder is skipped, so that
// a folder that already has one can get another.
func (a *app) personClient() (*api.Client, error) {
	host := a.hostname()
	token, source := os.Getenv("JOHNNYCAT_TOKEN"), "env"
	if token == "" {
		token, source = creds.Token(host), "login"
	}
	if token == "" {
		return nil, tr.NotSignedIn.Errorf(host)
	}
	a.source = source
	return api.New(host, token, Version)
}

// person returns who is signed in, and refuses a service token.
func (a *app) person(ctx context.Context, c *api.Client) (api.Me, error) {
	me, err := c.Me(ctx)
	if err == nil && me.Type == "service" {
		err = tr.NeedLogin.Errorf()
	}
	return me, err
}

func (a *app) projectsCreateCmd() *cobra.Command {
	var workspace string
	cmd := a.jsonFlag(&cobra.Command{
		Use: tr.ProjectsCreateUse.String(), Short: tr.ProjectsCreateShort.String(), Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			c, err := a.personClient()
			if err != nil {
				return err
			}
			me, err := a.person(ctx, c)
			if err != nil {
				return err
			}
			ws, err := a.pickWorkspace(me.Workspaces, workspace)
			if err != nil {
				return err
			}
			id, err := c.CreateProject(ctx, ws.ID, args[0])
			if err != nil {
				return err
			}
			// The environments are the server's to say.
			p := api.Project{ID: id, Slug: args[0], WorkspaceID: ws.ID, WorkspaceName: ws.Name}
			if ps, err := c.Projects(ctx); err == nil {
				for _, got := range ps {
					if got.ID == id {
						p = got
					}
				}
			}
			if a.json {
				return a.printJSON(map[string]any{
					"id": p.ID, "slug": p.Slug, "workspace_id": ws.ID, "workspace_name": ws.Name,
					"environments": append([]string{}, p.Environments...),
				})
			}
			fmt.Fprintln(a.out, tr.ProjectCreated.Sprintf(p.Slug, ws.Name, strings.Join(p.Environments, ", ")))
			return nil
		},
	})
	cmd.Flags().StringVar(&workspace, "workspace", "", tr.FlagWorkspace.String())
	return cmd
}

// pickWorkspace takes the only one, the one of the flag (name or id), or asks.
func (a *app) pickWorkspace(all []api.Workspace, ref string) (api.Workspace, error) {
	names := make([]string, len(all))
	for i, w := range all {
		names[i] = w.Name
	}
	switch {
	case len(all) == 0:
		return api.Workspace{}, tr.NoWorkspaces.Errorf()
	case ref != "":
		var found []api.Workspace
		for _, w := range all {
			if w.ID == ref {
				return w, nil
			}
			if strings.EqualFold(w.Name, ref) {
				found = append(found, w)
			}
		}
		switch len(found) {
		case 0:
			return api.Workspace{}, tr.WorkspaceNotFound.Errorf(ref, strings.Join(names, ", "))
		case 1:
			return found[0], nil
		}
		return api.Workspace{}, tr.WorkspaceAmbiguous.Errorf(ref)
	case len(all) > 1 && !a.interactive():
		return api.Workspace{}, tr.NeedWorkspace.Errorf(strings.Join(names, ", "))
	}
	i, err := a.choose(tr.PromptWorkspace.String(), names)
	if err != nil {
		return api.Workspace{}, err
	}
	return all[i], nil
}

// tokenProject is the project of the flag, of the variable or of the linked
// folder, and the environment asked for, which may be empty.
func (a *app) tokenProject(ctx context.Context, c *api.Client) (api.Project, string, error) {
	file, err := readProject()
	if err != nil {
		return api.Project{}, "", err
	}
	ref := first(a.project, os.Getenv("JOHNNYCAT_PROJECT"), file.Project)
	if ref == "" {
		return api.Project{}, "", tr.NeedProject.Errorf()
	}
	env := first(a.env, os.Getenv("JOHNNYCAT_ENV"))
	// The environment of the folder goes with the project of the folder only.
	if env == "" && ref == file.Project {
		env = file.Environment
	}
	ps, err := c.Projects(ctx)
	if err != nil {
		return api.Project{}, "", err
	}
	p, err := findProject(ps, ref)
	return p, env, err
}

func accessLabel(canWrite bool) string {
	if canWrite {
		return tr.AccessWrite.String()
	}
	return tr.AccessRead.String()
}

func (a *app) tokensCmd() *cobra.Command {
	cmd := a.jsonFlag(&cobra.Command{
		Use: "tokens", Short: tr.TokensShort.String(), Long: tr.TokensLong.String(), Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			c, err := a.personClient()
			if err != nil {
				return err
			}
			if _, err := a.person(ctx, c); err != nil {
				return err
			}
			p, _, err := a.tokenProject(ctx, c)
			if err != nil {
				return err
			}
			ts, err := c.Tokens(ctx, p.ID)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(map[string]any{"project_id": p.ID, "project": p.Slug, "tokens": append([]api.ServiceToken{}, ts...)})
			}
			if len(ts) == 0 {
				fmt.Fprintln(a.err, tr.NoTokens.Sprintf(p.Slug))
				return nil
			}
			day := func(t *time.Time, none string) string {
				if t == nil {
					return none
				}
				return t.Local().Format("2006-01-02")
			}
			rows := [][]string{{tr.ColName.String(), tr.ColEnvironment.String(), tr.ColAccess.String(), tr.ColExpires.String(), tr.ColLastUsed.String(), "ID"}}
			for _, t := range ts {
				rows = append(rows, []string{t.Name, t.Environment, accessLabel(t.CanWrite), day(t.ExpiresAt, tr.DoesNotExpire.String()), day(t.LastUsedAt, tr.Never.String()), t.ID})
			}
			return a.table(rows)
		},
	})
	cmd.AddCommand(a.tokensCreateCmd(), a.tokensRevokeCmd())
	return cmd
}

// clipboard finds the program that takes text into the clipboard. The value
// goes through standard input: as an argument it would be in `ps`.
var clipboard = func() (func(string) error, bool) {
	var candidates [][]string
	switch runtime.GOOS {
	case "darwin":
		candidates = [][]string{{"pbcopy"}}
	case "windows":
		candidates = [][]string{{"clip.exe"}}
	default:
		if os.Getenv("WAYLAND_DISPLAY") != "" {
			candidates = append(candidates, []string{"wl-copy"})
		}
		candidates = append(candidates, []string{"xclip", "-selection", "clipboard"}, []string{"xsel", "--clipboard", "--input"})
	}
	for _, c := range candidates {
		path, err := exec.LookPath(c[0])
		if err != nil {
			continue
		}
		return func(text string) error {
			cmd := exec.Command(path, c[1:]...)
			cmd.Stdin = strings.NewReader(text)
			return cmd.Run()
		}, true
	}
	return nil, false
}

func (a *app) tokensCreateCmd() *cobra.Command {
	var (
		write, store, toClipboard, reveal, yes bool
		expires, output                        string
	)
	cmd := &cobra.Command{
		Use: tr.TokensCreateUse.String(), Short: tr.TokensCreateShort.String(), Long: tr.TokensCreateLong.String(), Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, name := cmd.Context(), args[0]
			// Everything that can be refused is refused before the token exists.
			chosen := 0
			for _, on := range []bool{store, toClipboard, output != "", reveal} {
				if on {
					chosen++
				}
			}
			switch chosen {
			case 0:
				return tr.TokenNeedDestination.Errorf()
			case 1:
			default:
				return tr.TokenOneDestination.Errorf()
			}
			days, ok := map[string]int{"7": 7, "30": 30, "90": 90, "365": 365, "never": 0}[expires]
			if !ok {
				return tr.TokenBadExpires.Errorf(expires)
			}
			c, err := a.personClient()
			if err != nil {
				return err
			}
			me, err := a.person(ctx, c)
			if err != nil {
				return err
			}
			p, env, err := a.tokenProject(ctx, c)
			if err != nil {
				return err
			}
			if env == "" {
				return tr.NeedEnv.Errorf()
			}
			if err := hasEnvironment(p, env); err != nil {
				return err
			}
			if !yes && isProd(api.Env{Name: env, Production: p.IsProduction(env)}) {
				if a.json || !a.interactive() {
					return tr.TokenCreateRequired.Errorf(p.Slug, env)
				}
				if !a.ask(tr.TokenCreatePrompt.Sprintf(name, p.Slug, env, accessLabel(write)), false) {
					return tr.CancelledNothingChanged.Errorf()
				}
			}

			// The destination is made ready first: a token nobody received would stay behind.
			deliver, delivered, where := func(string) error { return nil }, "", ""
			var after string
			switch {
			case store:
				dir := here()
				delivered, where = "folder", dir
				deliver = func(token string) error {
					inKeyring, err := creds.SaveFolder(dir, c.Host, token)
					if err != nil {
						return err
					}
					if err := a.link(p, env); err != nil {
						return err
					}
					after = tr.TokenStored.Sprintf(name, dir)
					if !inKeyring {
						after += "\n" + tr.LoginNoKeyring.String()
					}
					return nil
				}
			case toClipboard:
				toClip, found := clipboard()
				if !found {
					return tr.NoClipboard.Errorf()
				}
				delivered, deliver, after = "clipboard", toClip, tr.TokenInClipboard.String()
			case output != "":
				path, err := filepath.Abs(output)
				if err != nil {
					return err
				}
				f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
				if errors.Is(err, fs.ErrExist) {
					return tr.TokenFileExists.Errorf(path)
				}
				if err != nil {
					return err
				}
				// An empty file is not left behind when the token is not created or not written.
				defer func() {
					f.Close()
					if st, err := os.Stat(path); err == nil && st.Size() == 0 {
						os.Remove(path)
					}
				}()
				delivered, where, after = "file", path, tr.TokenInFile.Sprintf(path)
				deliver = func(token string) error {
					if _, err := f.WriteString(token + "\n"); err != nil {
						return err
					}
					return f.Close()
				}
			case reveal:
				delivered = "stdout"
			}

			token, err := c.CreateToken(ctx, p.ID, name, env, write, days)
			if err != nil {
				return err
			}
			// The server answers only with the value: the id and the date come from the list.
			created := a.justCreated(ctx, c, p.ID, name, env, me.Email)
			if err := deliver(token); err != nil {
				if created != nil && c.RevokeToken(ctx, p.ID, created.ID) == nil {
					return tr.TokenNotDelivered.Errorf(err)
				}
				return tr.TokenLeftBehind.Errorf(name, err, name)
			}

			var expiresAt *time.Time
			if created != nil {
				expiresAt = created.ExpiresAt
			} else if days > 0 {
				t := time.Now().AddDate(0, 0, days)
				expiresAt = &t
			}
			if a.json {
				doc := map[string]any{"name": name, "project_id": p.ID, "project": p.Slug, "environment": env, "can_write": write, "delivered": delivered}
				if created != nil {
					doc["id"] = created.ID
				}
				if expiresAt != nil {
					doc["expires_at"] = expiresAt
				}
				if where != "" {
					doc["path"] = where
				}
				if reveal {
					doc["token"] = token
				}
				return a.printJSON(doc)
			}
			validity := tr.TokenNeverExpires.String()
			if expiresAt != nil {
				validity = tr.TokenExpiresOn.Sprintf(expiresAt.Local().Format("2006-01-02"))
			}
			fmt.Fprintln(a.err, tr.TokenCreated.Sprintf(name, p.Slug, env, accessLabel(write), validity))
			if after != "" {
				fmt.Fprintln(a.err, after)
			}
			if reveal {
				fmt.Fprintln(a.out, token)
			}
			return nil
		},
	}
	f := cmd.Flags()
	f.BoolVar(&write, "write", false, tr.FlagTokenWrite.String())
	f.StringVar(&expires, "expires", "90", tr.FlagTokenExpires.String())
	f.BoolVar(&store, "store", false, tr.FlagTokenStore.String())
	f.BoolVar(&toClipboard, "copy", false, tr.FlagTokenCopy.String())
	f.StringVarP(&output, "output", "o", "", tr.FlagTokenOutput.String())
	f.BoolVar(&reveal, "reveal", false, tr.FlagTokenReveal.String())
	return a.confirmFlags(cmd, &yes)
}

// justCreated finds, in the list, the token this command has just created: the
// newest one with that name in that environment, made by this person a moment
// ago. Nil when the list does not settle it.
func (a *app) justCreated(ctx context.Context, c *api.Client, projectID, name, env, email string) *api.ServiceToken {
	ts, err := c.Tokens(ctx, projectID)
	if err != nil {
		return nil
	}
	var found *api.ServiceToken
	for i, t := range ts {
		if t.Name != name || t.Environment != env || t.CreatedBy != email || time.Since(t.CreatedAt) > 2*time.Minute {
			continue
		}
		if found == nil || t.CreatedAt.After(found.CreatedAt) {
			found = &ts[i]
		}
	}
	return found
}

func (a *app) tokensRevokeCmd() *cobra.Command {
	var yes bool
	return a.confirmFlags(&cobra.Command{
		Use: tr.TokensRevokeUse.String(), Short: tr.TokensRevokeShort.String(), Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, ref := cmd.Context(), args[0]
			c, err := a.personClient()
			if err != nil {
				return err
			}
			if _, err := a.person(ctx, c); err != nil {
				return err
			}
			p, _, err := a.tokenProject(ctx, c)
			if err != nil {
				return err
			}
			ts, err := c.Tokens(ctx, p.ID)
			if err != nil {
				return err
			}
			// Only an environment asked for here narrows the search: the one of the folder does not.
			env := first(a.env, os.Getenv("JOHNNYCAT_ENV"))
			var found []api.ServiceToken
			if i := slices.IndexFunc(ts, func(t api.ServiceToken) bool { return t.ID == ref }); i >= 0 {
				found = ts[i : i+1]
			} else {
				for _, t := range ts {
					if t.Name == ref && (env == "" || t.Environment == env) {
						found = append(found, t)
					}
				}
			}
			switch len(found) {
			case 0:
				return tr.TokenNotFound.Errorf(ref, p.Slug)
			case 1:
			default:
				ids := make([]string, len(found))
				for i, t := range found {
					ids[i] = t.ID + " (" + t.Environment + ")"
				}
				return tr.TokenAmbiguous.Errorf(ref, strings.Join(ids, ", "))
			}
			t := found[0]
			if !yes {
				if a.json || !a.interactive() {
					return tr.TokenRevokeRequired.Errorf(t.Name, p.Slug, t.Environment)
				}
				if !a.ask(tr.TokenRevokePrompt.Sprintf(t.Name, p.Slug, t.Environment), false) {
					return tr.CancelledNothingChanged.Errorf()
				}
			}
			if err := c.RevokeToken(ctx, p.ID, t.ID); err != nil {
				return err
			}
			if a.json {
				return a.printJSON(map[string]any{"revoked": t.ID, "name": t.Name, "project_id": p.ID, "project": p.Slug, "environment": t.Environment})
			}
			fmt.Fprintln(a.err, tr.TokenRevoked.Sprintf(t.Name, p.Slug, t.Environment))
			return nil
		},
	}, &yes)
}
