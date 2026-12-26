// Package apitest watches the local API in tests: importing it makes every
// request of the test program fail loudly when the answer has null where a
// list or map belongs. The API answers with an empty one.
package apitest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
)

// Nullable are the fields that hold one thing or none, and say none as null.
var Nullable = []string{"hint"}

func init() { http.DefaultTransport = watch{http.DefaultTransport} }

type watch struct{ http.RoundTripper }

func (w watch) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := w.RoundTripper.RoundTrip(r)
	if err != nil || !strings.HasPrefix(r.URL.Path, "/api/") || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		return resp, err
	}
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return nil, err
	}
	resp.Body = io.NopCloser(bytes.NewReader(raw))
	if at := Nulls(raw); len(at) > 0 {
		panic(fmt.Sprintf("%s %s answers null at %s: the API answers with an empty list or map (or name the field in apitest.Nullable, if it is neither)", r.Method, r.URL.Path, strings.Join(at, ", ")))
	}
	return resp, nil
}

// Nulls are the places of a JSON answer that are null and must not be.
func Nulls(raw []byte) []string {
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return nil
	}
	var out []string
	var look func(at, key string, v any)
	look = func(at, key string, v any) {
		switch v := v.(type) {
		case nil:
			if !slices.Contains(Nullable, key) {
				out = append(out, at)
			}
		case map[string]any:
			for k, x := range v {
				look(at+"."+k, k, x)
			}
		case []any:
			for _, x := range v {
				look(at+"[]", "", x)
			}
		}
	}
	look("the answer", "", v)
	slices.Sort(out)
	return slices.Compact(out)
}
