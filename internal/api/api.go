// Package api serves requests over HTTP (spec 13): the reads that kalka's page
// asks for (package reads), and what the daemon's own requests are made of.
package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/golbinski/kalka/internal/core"
	"github.com/golbinski/kalka/internal/reads"
)

func answer(w http.ResponseWriter, a reads.Answer) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(a.Status)
	_, _ = w.Write(a.JSON())
}

// WriteJSON answers with v.
func WriteJSON(w http.ResponseWriter, code int, v any) {
	answer(w, reads.Answer{Status: code, Value: v})
}

// Problem is the body of a failed request.
type Problem = reads.Problem

// Fail answers with an error and its kind (spec 12.3).
func Fail(w http.ResponseWriter, code int, err error) { answer(w, reads.Failed(code, err)) }

// Get answers a GET with what f returns; an error has the status code.
func Get(code int, f func(*http.Request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, err := f(r)
		if err != nil {
			Fail(w, code, err)
			return
		}
		WriteJSON(w, http.StatusOK, v)
	}
}

// List answers a GET with the list of a scope, read from ?team= (spec
// 13).
func List(n *core.Node, f func(core.Scope) any) http.HandlerFunc {
	return Get(http.StatusBadRequest, func(r *http.Request) (any, error) {
		sc, err := n.ResolveScope(r.URL.Query().Get("team"))
		if err != nil {
			return nil, err
		}
		return f(sc), nil
	})
}

// ReadBody decodes the JSON body of a request.
func ReadBody(r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return fmt.Errorf("bad request body: %w", err)
	}
	return nil
}
