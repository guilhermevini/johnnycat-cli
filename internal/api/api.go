// Package api is the HTTP client for the johnnycat API.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/guilhermevini/johnnycat-cli/internal/i18n"
)

type Client struct {
	Host      string
	Token     string
	UserAgent string
	http      *http.Client
}

// Error is the error response from the API.
type Error struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Message }

// down marks a failure to get an answer from the server, as opposed to an answer that refuses.
type down struct{ error }

func (d down) Unwrap() error { return d.error }

// Unavailable says whether the server could not be reached or failed on its side
// (5xx). A refusal such as 401, 403 or 404 is an answer, not unavailability.
func Unavailable(err error) bool {
	var d down
	var ae *Error
	return errors.As(err, &d) || (errors.As(err, &ae) && ae.Status >= 500)
}

// New refuses HTTP without TLS outside the local machine: token and secrets would travel in the clear.
func New(host, token, version string) (*Client, error) {
	host = strings.TrimRight(host, "/")
	u, err := url.Parse(host)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, i18n.T.InvalidHost.Errorf(host)
	}
	if u.Scheme == "http" && u.Hostname() != "localhost" && !net.ParseIP(u.Hostname()).IsLoopback() {
		return nil, i18n.T.NotHTTPS.Errorf(host)
	}
	return &Client{Host: host, Token: token, UserAgent: "johnnycat-cli/" + version, http: &http.Client{
		Timeout: 30 * time.Second,
		// The API does not redirect. Following a redirect could take the token somewhere else.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Host+"/api/v1"+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	// The API writes its error messages in this language.
	req.Header.Set("Accept-Language", i18n.Current().Tag())
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return down{i18n.T.Unreachable.Errorf(c.Host, err)}
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return down{err}
	}
	if res.StatusCode >= 300 {
		var e struct{ Error *Error }
		if json.Unmarshal(raw, &e) != nil || e.Error == nil {
			if res.StatusCode >= 500 {
				return down{i18n.T.BadStatus.Errorf(c.Host, res.StatusCode)}
			}
			return i18n.T.BadStatus.Errorf(c.Host, res.StatusCode)
		}
		e.Error.Status = res.StatusCode
		return e.Error
	}
	if out == nil || res.StatusCode == http.StatusNoContent {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return i18n.T.BadResponse.Errorf(c.Host, err)
	}
	return nil
}

type Me struct {
	Type        string `json:"type"` // user or service
	Name        string `json:"name"`
	Email       string `json:"email,omitempty"`
	ProjectID   string `json:"project_id,omitempty"`
	Project     string `json:"project,omitempty"`
	Environment string `json:"environment,omitempty"`
	// Whether the environment is production; nil in a server that does not say.
	Production *bool `json:"production,omitempty"`
	// When a service token expires; nil when it never does or the server does not say.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	// The workspaces of a person; a service token has none.
	Workspaces []Workspace `json:"workspaces,omitempty"`
}

type Workspace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

func (c *Client) Me(ctx context.Context) (m Me, err error) {
	err = c.do(ctx, "GET", "/me", nil, &m)
	return
}

func (c *Client) Logout(ctx context.Context) error {
	return c.do(ctx, "POST", "/auth/logout", nil, nil)
}

type Device struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

func (c *Client) StartDevice(ctx context.Context, hostname string) (d Device, err error) {
	err = c.do(ctx, "POST", "/auth/device", map[string]string{"hostname": hostname}, &d)
	return
}

// OIDCLogin trades the token GitHub Actions issued for this run for a short
// access to the environment of the trust rule.
func (c *Client) OIDCLogin(ctx context.Context, identity, token string) (string, error) {
	var out struct{ Token string }
	err := c.do(ctx, "POST", "/auth/oidc", map[string]string{"identity": identity, "token": token}, &out)
	return out.Token, err
}

func (c *Client) PollDevice(ctx context.Context, deviceCode string) (string, error) {
	var out struct{ Token string }
	err := c.do(ctx, "POST", "/auth/device/token", map[string]string{"device_code": deviceCode}, &out)
	return out.Token, err
}

type Project struct {
	ID            string   `json:"id"`
	Slug          string   `json:"slug"`
	WorkspaceID   string   `json:"workspace_id"`
	WorkspaceName string   `json:"workspace_name"`
	Environments  []string `json:"environments"`
	// Which environments are production; nil in a server that does not say.
	Production []string `json:"production"`
}

// IsProduction is nil when the server does not say.
func (p Project) IsProduction(env string) *bool {
	if p.Production == nil {
		return nil
	}
	v := slices.Contains(p.Production, env)
	return &v
}

func (c *Client) Projects(ctx context.Context) ([]Project, error) {
	var out struct{ Projects []Project }
	err := c.do(ctx, "GET", "/projects", nil, &out)
	return out.Projects, err
}

// CreateProject returns the id of the new project.
func (c *Client) CreateProject(ctx context.Context, workspaceID, slug string) (string, error) {
	var out struct{ ID string }
	err := c.do(ctx, "POST", "/workspaces/"+url.PathEscape(workspaceID)+"/projects", map[string]string{"slug": slug}, &out)
	return out.ID, err
}

// ServiceToken is what the server tells about a token; the value is not part of it.
type ServiceToken struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Environment string     `json:"environment"`
	CanWrite    bool       `json:"can_write"`
	CreatedBy   string     `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
}

func (c *Client) Tokens(ctx context.Context, projectID string) ([]ServiceToken, error) {
	var out struct{ Tokens []ServiceToken }
	err := c.do(ctx, "GET", "/projects/"+url.PathEscape(projectID)+"/tokens", nil, &out)
	return out.Tokens, err
}

// CreateToken returns the value of the new token, which the server shows only
// here. days is 0 for a token that does not expire.
func (c *Client) CreateToken(ctx context.Context, projectID, name, env string, canWrite bool, days int) (string, error) {
	var out struct{ Token string }
	err := c.do(ctx, "POST", "/projects/"+url.PathEscape(projectID)+"/tokens",
		map[string]any{"name": name, "environment": env, "can_write": canWrite, "expires_in_days": days}, &out)
	return out.Token, err
}

func (c *Client) RevokeToken(ctx context.Context, projectID, id string) error {
	return c.do(ctx, "DELETE", "/projects/"+url.PathEscape(projectID)+"/tokens/"+url.PathEscape(id), nil, nil)
}

// Env points to an environment of a project.
// Project is the project name, when already known; it is used only in messages.
// Production is nil when it was not asked yet or the server does not say.
type Env struct {
	ProjectID, Name, Project string
	Production               *bool
}

func (e Env) path() string {
	return "/projects/" + url.PathEscape(e.ProjectID) + "/environments/" + url.PathEscape(e.Name) + "/secrets"
}

type Secret struct {
	Name      string    `json:"name"`
	Value     string    `json:"value"`
	Version   int       `json:"version"`
	UpdatedBy string    `json:"updated_by"`
	UpdatedAt time.Time `json:"updated_at"`
	// Origin is "own" or "inherited"; a server from before inheritance says nothing.
	Origin        string `json:"origin"`
	InheritedFrom string `json:"inherited_from"` // "project/environment" of the parent
}

func (c *Client) Secrets(ctx context.Context, e Env, values bool) ([]Secret, error) {
	var out struct{ Secrets []Secret }
	path := e.path()
	if !values {
		path += "?names_only=true"
	}
	err := c.do(ctx, "GET", path, nil, &out)
	return out.Secrets, err
}

func (c *Client) Secret(ctx context.Context, e Env, name string) (s Secret, err error) {
	err = c.do(ctx, "GET", e.path()+"/"+url.PathEscape(name), nil, &s)
	return
}

// Comparison says how an environment differs from another, without any value.
type Comparison struct {
	OnlyHere  []string `json:"only_here"`
	OnlyThere []string `json:"only_there"`
	Different []string `json:"different"`
	Equal     int      `json:"equal"`
}

func (c *Client) Compare(ctx context.Context, e Env, with string) (d Comparison, err error) {
	err = c.do(ctx, "GET", e.path()+"/compare?with="+url.QueryEscape(with), nil, &d)
	return
}

type Changes struct{ Changed, Deleted []string }

func (c *Client) Update(ctx context.Context, e Env, set map[string]string, del []string) (ch Changes, err error) {
	err = c.do(ctx, "PATCH", e.path(), map[string]any{"set": set, "delete": del}, &ch)
	return
}
