package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/golbinski/kalka/internal/core"
	"github.com/golbinski/kalka/internal/reads"
)

// Mount serves the requests that change nothing on mux, with the live
// updates, and answers an unknown one.
func Mount(mux *http.ServeMux, a reads.API) {
	for _, route := range a.Routes() {
		mux.HandleFunc("GET "+route.Path, func(w http.ResponseWriter, r *http.Request) {
			answer(w, route.Answer(r.Context(), r.URL.Query()))
		})
	}
	mux.HandleFunc("GET /api/events", func(w http.ResponseWriter, r *http.Request) { events(a.Node.Bus(), w, r) })
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) { Fail(w, http.StatusNotFound, reads.ErrNoRoute) })
}

// ReadOnly is the whole API of a project folder (spec 14.1): the reads,
// and a refusal of every request that would change something.
func ReadOnly(a reads.API) http.Handler {
	mux := http.NewServeMux()
	Mount(mux, a)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if no, refused := reads.Refused(r.Method); refused {
			answer(w, no)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

// events streams bus events as server-sent events. A page counts as
// a connected UI; a desktop shell's control stream (?shell=1) counts as an
// attached shell instead, which then presents notices.
func events(b *core.Bus, w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	subscribe := b.Subscribe
	if r.URL.Query().Get("shell") == "1" {
		subscribe = b.SubscribeShell
	}
	ch, cancel := subscribe()
	defer cancel()
	_, _ = w.Write([]byte(": hello\n\n"))
	fl.Flush()
	t := time.NewTicker(25 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-t.C:
			_, _ = w.Write([]byte(": ping\n\n"))
		case e := <-ch:
			data, err := json.Marshal(e.Data)
			if err != nil {
				continue
			}
			_, _ = w.Write([]byte("event: " + e.Type + "\ndata: " + string(data) + "\n\n"))
		}
		fl.Flush()
	}
}
