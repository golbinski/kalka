package rtc

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/golbinski/kalka/internal/peerjs"
)

// Whatever goes wrong while connecting, the error names the server and the
// cause, and neither the proof nor the token.
// kalka: kalka.teams#proof-stays-here
func TestErrorsCarryNoProof(t *testing.T) {
	serve := func(h http.HandlerFunc) string {
		s := httptest.NewServer(h)
		t.Cleanup(s.Close)
		return "ws" + strings.TrimPrefix(s.URL, "http") + "/peerjs"
	}
	says := func(msg string) string {
		return serve(func(w http.ResponseWriter, r *http.Request) {
			c, err := websocket.Accept(w, r, nil)
			if err != nil {
				return
			}
			defer c.CloseNow()
			if msg != "" {
				_ = c.Write(r.Context(), websocket.MessageText, []byte(msg))
			}
			_ = c.Close(websocket.StatusPolicyViolation, "no")
		})
	}
	secure := httptest.NewTLSServer(http.NotFoundHandler())
	defer secure.Close()
	for name, at := range map[string]string{
		"nobody answers": "ws://127.0.0.1:1/peerjs",
		"unknown host":   "ws://kalka.invalid/peerjs",
		"another server": serve(http.NotFound),
		"a redirect": serve(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://127.0.0.1:1/other?"+r.URL.RawQuery, http.StatusFound)
		}),
		"a loop":          serve(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, r.URL.String(), http.StatusFound) }),
		"not trusted":     "wss" + strings.TrimPrefix(secure.URL, "https") + "/peerjs",
		"too slow":        serve(func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }),
		"closed at once":  says(""),
		"no JSON":         says("hello"),
		"refused":         says(`{"type":"ERROR","payload":{"msg":"Invalid key provided"}}`),
		"taken":           says(`{"type":"ID-TAKEN"}`),
		"another message": says(`{"type":"OFFER"}`),
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		_, err := DialQuery(ctx, peerjs.Server{URL: at, Key: "peerjs"}, "abc", url.Values{"kproof": {"sEcReTpRoOf"}})
		cancel()
		if err == nil {
			t.Errorf("%s: no error", name)
			continue
		}
		for _, never := range []string{"kproof", "sEcReTpRoOf", "token", "?"} {
			if said := fmt.Sprintf("%v %+v", err, err); strings.Contains(said, never) {
				t.Errorf("%s: %q in %s", name, never, said)
			}
		}
		if name != "taken" && !strings.Contains(err.Error(), at) {
			t.Errorf("%s: the server is not named: %v", name, err)
		}
		t.Logf("%s: %v", name, err)
	}
}
