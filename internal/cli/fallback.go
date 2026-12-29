package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/guilhermevini/johnnycat-cli/internal/api"
	"github.com/guilhermevini/johnnycat-cli/internal/creds"
	"github.com/guilhermevini/johnnycat-cli/internal/fallback"
)

// fallbackFlags decide whether `run` keeps and uses an encrypted copy of the
// last secrets read. It does by default, for a server that has to come back up
// by itself and for a person working with a poor connection alike.
type fallbackFlags struct {
	on, off, only bool
	maxAge        time.Duration
}

func (f *fallbackFlags) add(cmd *cobra.Command) {
	// --fallback was needed with a person's login in 0.4.0; it is now the default and still accepted.
	cmd.Flags().BoolVar(&f.on, "fallback", false, tr.FlagFallback.String())
	cmd.Flags().MarkHidden("fallback")
	cmd.Flags().BoolVar(&f.off, "no-fallback", false, tr.FlagNoFallback.String())
	cmd.Flags().BoolVar(&f.only, "fallback-only", false, tr.FlagFallbackOnly.String())
	cmd.Flags().DurationVar(&f.maxAge, "fallback-max-age", 7*24*time.Hour, tr.FlagFallbackMaxAge.String())
	cmd.MarkFlagsMutuallyExclusive("no-fallback", "fallback")
	cmd.MarkFlagsMutuallyExclusive("no-fallback", "fallback-only")
}

// runValues reads the secrets for `run`. When the server cannot be reached, or
// fails on its side, it uses the copy. A refusal is never worked around: it
// deletes the copy, so that revoking a token does take the access away.
func (a *app) runValues(ctx context.Context, f fallbackFlags) (map[string]string, error) {
	c, err := a.client()
	if err != nil {
		return nil, err
	}
	// An access traded in GitHub Actions is new on every command: a copy keyed
	// by it could never be read back, and would only leave secrets on the runner.
	enabled := !f.off && a.source != "oidc"
	file, err := readProject()
	if err != nil {
		return nil, err
	}
	// What was asked for, as it can be known without the network.
	scope := c.Host + "\x00" + first(a.project, os.Getenv("JOHNNYCAT_PROJECT"), file.Project) + "\x00" + first(a.env, os.Getenv("JOHNNYCAT_ENV"), file.Environment)
	config, err := creds.Dir()
	if err != nil && f.only {
		return nil, err
	}
	if err != nil && enabled {
		// Nowhere to keep a copy: the program still has to start.
		enabled = false
		fmt.Fprintln(a.err, tr.FallbackNotSaved.Sprintf(err))
	}
	dir := filepath.Join(config, "fallback")

	var cause error
	if !f.only {
		vars, err := a.fetch(ctx, c)
		if err == nil {
			if enabled {
				if err := fallback.Save(dir, c.Token, scope, vars, time.Now()); err != nil {
					fmt.Fprintln(a.err, tr.FallbackNotSaved.Sprintf(err))
				}
			}
			return vars, nil
		}
		var ae *api.Error
		if errors.As(err, &ae) && (ae.Status == 401 || ae.Status == 403 || ae.Status == 404) {
			fallback.Delete(dir, c.Token, scope)
			return nil, err
		}
		if !enabled || !api.Unavailable(err) || ctx.Err() != nil {
			return nil, err
		}
		cause = err
	}

	vars, at, err := fallback.Load(dir, c.Token, scope)
	switch {
	case errors.Is(err, fallback.ErrNone):
		if cause != nil {
			return nil, cause
		}
		return nil, tr.FallbackNone.Errorf()
	case errors.Is(err, fallback.ErrUnreadable):
		fallback.Delete(dir, c.Token, scope)
		return nil, withCause(cause, tr.FallbackUnreadable.Errorf())
	case err != nil:
		return nil, withCause(cause, err)
	}
	when := at.Local().Format(tr.DateLayout.String())
	if time.Since(at) > f.maxAge {
		fallback.Delete(dir, c.Token, scope)
		return nil, withCause(cause, tr.FallbackExpired.Errorf(when))
	}
	if cause != nil {
		fmt.Fprintln(a.err, tr.FallbackBecause.Sprintf(cause))
	}
	fmt.Fprintln(a.err, tr.FallbackUsing.Sprintf(when))
	return vars, nil
}

// withCause keeps the reason the server was not used in front of why the copy did not help.
func withCause(cause, err error) error {
	if cause == nil {
		return err
	}
	return fmt.Errorf("%w; %w", cause, err)
}
