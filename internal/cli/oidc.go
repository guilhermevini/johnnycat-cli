package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/guilhermevini/johnnycat-cli/internal/api"
)

// oidcToken asks GitHub Actions for the OIDC token of this run, with the
// server's address as audience, and trades it for a short access. The audience
// ties the token to that server: another one cannot reuse it.
func oidcToken(host, identity string) (string, error) {
	reqURL, reqToken := os.Getenv("ACTIONS_ID_TOKEN_REQUEST_URL"), os.Getenv("ACTIONS_ID_TOKEN_REQUEST_TOKEN")
	if reqURL == "" || reqToken == "" {
		return "", tr.OIDCNotActions.Errorf()
	}
	c, err := api.New(host, "", Version)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	u, err := url.Parse(reqURL)
	if err != nil {
		return "", tr.OIDCRequestFailed.Errorf(err)
	}
	q := u.Query()
	q.Set("audience", c.Host)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		return "", tr.OIDCRequestFailed.Errorf(err)
	}
	req.Header.Set("Authorization", "Bearer "+reqToken)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", tr.OIDCRequestFailed.Errorf(err)
	}
	defer res.Body.Close()
	var out struct{ Value string }
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&out); err != nil || res.StatusCode != 200 || out.Value == "" {
		return "", tr.OIDCRequestFailed.Errorf(fmt.Errorf("status %d", res.StatusCode))
	}
	return c.OIDCLogin(ctx, identity, out.Value)
}
