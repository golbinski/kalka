package github

import (
	"context"
	"fmt"
	"strconv"
	"time"

	bp "github.com/golbinski/kalka/internal/blueprint"
	"github.com/golbinski/kalka/internal/ghref"
)

// Answer is what GitHub said to one request.
type Answer struct {
	Status int
	Body   []byte
	// Reset is when a reached limit ends; zero when GitHub does not say.
	Reset time.Time
}

// Client asks GitHub. An error is a request that got no answer.
type Client interface {
	// API asks for an endpoint, repos/…, of GitHub's API; accept "" means
	// JSON.
	API(ctx context.Context, endpoint, accept string) (Answer, error)
	// File is a file of a repository at a commit, a branch or a tag.
	File(ctx context.Context, repo, at, path string) (Answer, error)
	// SignedIn: it asks with somebody's login.
	SignedIn() bool
}

// Visitor asks as somebody who is not signed in: 60 requests an hour to
// the API; files do not count.
type Visitor struct {
	// Fetch sends the requests: HTTP, or the browser's own fetch in kalka's
	// page, which saves it a third of its size.
	Fetch Fetch
	// APIBase and RawBase replace the two hosts (tests).
	APIBase, RawBase string
}

// Fetch asks for an address with an Accept header, unless accept is "",
// and with no other header of its own; an answer larger than limit is an
// error.
type Fetch func(ctx context.Context, address, accept string, limit int64) (Answer, error)

const (
	apiBase = "https://api.github.com"
	rawBase = "https://raw.githubusercontent.com"
)

// maxAnswer bounds an answer of the API: the tree of a large folder.
const maxAnswer = 16 << 20

func (v Visitor) API(ctx context.Context, endpoint, accept string) (Answer, error) {
	return v.Fetch(ctx, or(v.APIBase, apiBase)+"/"+endpoint, accept, maxAnswer)
}

// File sends no header of its own: the host refuses the question a browser
// asks first when there is one.
func (v Visitor) File(ctx context.Context, repo, at, path string) (Answer, error) {
	return v.Fetch(ctx, or(v.RawBase, rawBase)+"/"+repo+"/"+ghref.EscapePath(at)+"/"+ghref.EscapePath(path), "", bp.MaxFile)
}

// SignedIn implements Client.
func (Visitor) SignedIn() bool { return false }

func or(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// NewAnswer is an answer with its limit's end read from the header reset.
func NewAnswer(status int, body []byte, reset string, limit int64) (Answer, error) {
	if int64(len(body)) > limit {
		return Answer{}, fmt.Errorf("the answer is larger than %d MB", limit>>20)
	}
	a := Answer{Status: status, Body: body}
	if n, err := strconv.ParseInt(reset, 10, 64); err == nil {
		a.Reset = time.Unix(n, 0)
	}
	return a, nil
}
