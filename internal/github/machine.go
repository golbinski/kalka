//go:build !js

// What only a kalka on a machine asks with: a web client and the gh program.
// The page in a browser has a fetch of its own, and leaves both out.

package github

import (
	"context"
	"io"
	"net/http"
	"net/url"

	"github.com/golbinski/kalka/internal/ghcli"
	"github.com/golbinski/kalka/internal/ghref"
)

// HTTP is Fetch over net/http.
func HTTP(ctx context.Context, address, accept string, limit int64) (Answer, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return Answer{}, err
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Answer{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return Answer{}, err
	}
	return NewAnswer(resp.StatusCode, body, resp.Header.Get("X-Ratelimit-Reset"), limit)
}

// Login asks with the login of the gh program.
type Login struct{}

// SignedIn implements Client.
func (Login) SignedIn() bool { return true }

func (Login) API(_ context.Context, endpoint, accept string) (Answer, error) {
	st, body, err := ghcli.CLI{}.Get(endpoint, accept)
	return Answer{Status: st, Body: body}, err
}

func (l Login) File(ctx context.Context, repo, at, path string) (Answer, error) {
	return l.API(ctx, "repos/"+repo+"/contents/"+ghref.EscapePath(path)+"?ref="+url.QueryEscape(at), "application/vnd.github.raw")
}
