// Package reads answers the requests of kalka's page that change nothing
// (spec 13): all that a page over a project folder asks for, and a part of
// the daemon's API. A request is a method and an address, an answer a status
// and a value, so it needs neither a web server nor a port, a lock or the
// network: package api serves it over HTTP, and in a browser kalka's page
// asks it directly.
package reads

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"

	"github.com/golbinski/kalka/internal/core"
	"github.com/golbinski/kalka/internal/rules"
)

// The statuses of HTTP that an answer can have.
const (
	ok         = 200
	badRequest = 400
	forbidden  = 403
	notFound   = 404
)

// Answer is what a request gets.
type Answer struct {
	Status int
	Value  any
}

// JSON is the answer's body.
func (a Answer) JSON() []byte {
	var b bytes.Buffer
	_ = json.NewEncoder(&b).Encode(a.Value)
	return b.Bytes()
}

// Problem is the body of a failed request.
type Problem struct {
	Error string `json:"error"`
	Kind  string `json:"kind,omitempty"`
	// Fields: messages per field of a plugin's settings (spec 10.6).
	Fields map[string]string `json:"fields,omitempty"`
}

// Failed is the answer that says an error and its kind (spec 12.3).
func Failed(status int, err error) Answer {
	return Answer{status, Problem{Error: err.Error(), Kind: core.KindOf(err), Fields: core.FieldsOf(err)}}
}

// or is the answer v, or with an error the one that has the status.
func or(status int, v any, err error) Answer {
	if err != nil {
		return Failed(status, err)
	}
	return Answer{ok, v}
}

// About is what `kalka version` prints, for the page.
type About struct {
	Version        string `json:"version"`
	WireProtocol   int    `json:"wire_protocol"`
	PluginProtocol int    `json:"plugin_protocol"`
}

// API answers the requests that change nothing.
type API struct {
	Node  *core.Node
	About About
	// Opened, if set, is told the path of each document that is opened
	// (spec 11.3: opening clears its handed-to-you item).
	Opened func(path string)
}

// Route is a path that can be read.
type Route struct {
	Path   string
	Answer func(ctx context.Context, q url.Values) Answer
}

// Routes are all of them, for the page in a browser as for the daemon.
func (a API) Routes() []Route {
	n := a.Node
	return []Route{
		{"/api/status", value(func() any { return n.State() })},
		{"/api/about", value(func() any { return a.About })},
		{"/api/blueprints", a.list(func(sc core.Scope) any { return n.BlueprintsIn(sc) })},
		{"/api/seeds", a.list(func(sc core.Scope) any { return n.SeedsIn(sc) })},
		{"/api/domains", a.list(func(sc core.Scope) any { return n.DomainsIn(sc) })},
		// The issues the blueprints name (spec 10.5).
		{"/api/issues", a.list(func(sc core.Scope) any { return n.IssuesIn(sc) })},
		{"/api/waiting", func(_ context.Context, q url.Values) Answer {
			v, err := n.Waiting(q.Get("team"))
			return or(badRequest, v, err)
		}},
		{"/api/unread", value(func() any { return n.Unread() })},
		{"/api/doc", a.doc},
		{"/api/context", a.context},
		{"/api/what-if", a.whatIf},
		{"/api/graph", a.graph},
		// The rule registry (spec 6.17): the app shows a rule's name and
		// meaning beside its diagnostics.
		{"/api/rules", value(func() any { return rules.All() })},
		// What releasing a domain document's current text would mean for the
		// held blueprints referencing it (spec 11.1).
		{"/api/domain-impact", func(_ context.Context, q url.Values) Answer {
			v, err := n.DomainImpact(q.Get("path"))
			return or(notFound, v, err)
		}},
	}
}

// ErrNoRoute answers an unknown address.
var ErrNoRoute = errors.New("no such API endpoint")

// Refused is the answer to a request that would change a project folder, or
// false when the method only reads (spec 14.1).
func Refused(method string) (Answer, bool) {
	if method == "GET" || method == "HEAD" {
		return Answer{}, false
	}
	return Failed(forbidden, core.ErrReadOnly), true
}

// Answer answers one request about a project folder.
func (a API) Answer(ctx context.Context, method, address string) Answer {
	if no, refused := Refused(method); refused {
		return no
	}
	u, err := url.Parse(address)
	if err != nil {
		return Failed(badRequest, err)
	}
	for _, r := range a.Routes() {
		if r.Path == u.Path {
			return r.Answer(ctx, u.Query())
		}
	}
	return Failed(notFound, ErrNoRoute)
}

func value(f func() any) func(context.Context, url.Values) Answer {
	return func(context.Context, url.Values) Answer { return Answer{ok, f()} }
}

// list answers with the list of a scope, read from ?team= (spec 13).
func (a API) list(f func(core.Scope) any) func(context.Context, url.Values) Answer {
	return func(_ context.Context, q url.Values) Answer {
		sc, err := a.Node.ResolveScope(q.Get("team"))
		if err != nil {
			return Failed(badRequest, err)
		}
		return Answer{ok, f(sc)}
	}
}

func (a API) doc(ctx context.Context, q url.Values) Answer {
	var ver int64
	if s := q.Get("v"); s != "" {
		if _, err := fmt.Sscanf(s, "%d", &ver); err != nil {
			return Failed(badRequest, errors.New("v must be a version number"))
		}
	}
	v, err := a.Node.DocumentAt(ctx, q.Get("path"), ver)
	if err != nil {
		return Failed(notFound, err)
	}
	if ver == 0 && a.Opened != nil {
		a.Opened(v.Path)
	}
	return Answer{ok, v}
}

// context is the agent context of a document (spec 6.18), the same as
// kalka context prints; ?full=1 as kalka context --full.
func (a API) context(_ context.Context, q url.Values) Answer {
	c, err := a.Node.AgentContext(q.Get("path"), q.Get("full") == "1")
	if err != nil {
		return Failed(badRequest, err)
	}
	return Answer{ok, map[string]any{"context": c, "markdown": c.Markdown()}}
}

// whatIf is what kalka what-if prints of a document (docs/what-if.md).
func (a API) whatIf(_ context.Context, q url.Values) Answer {
	l, err := a.Node.WhatIf(q.Get("path"))
	if err != nil {
		return Failed(badRequest, err)
	}
	return Answer{ok, map[string]any{"list": l, "markdown": l.Markdown()}}
}

// graph is the graph canvas around a document (spec 6.18, 11.1), the
// same lens kalka graph prints: ?path=, or ?team= and ?id= (the route
// names documents by kalka_id). rel says where the focus is held.
func (a API) graph(_ context.Context, q url.Values) Answer {
	path := q.Get("path")
	if id := q.Get("id"); id != "" {
		sc, err := a.Node.ResolveScope(q.Get("team"))
		if err != nil {
			return Failed(badRequest, err)
		}
		rel, err := a.Node.Locate(sc, id)
		if err != nil {
			return Failed(notFound, err)
		}
		path = rel
	}
	g, rel, err := a.Node.Graph(path)
	if err != nil {
		return Failed(badRequest, err)
	}
	// The tracker status of the cards is the reader's, beside the graph,
	// never in it (spec 10.5, 11.1).
	return Answer{ok, map[string]any{"graph": g, "rel": rel, "issues": a.Node.GraphIssues(g)}}
}
