package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"path/filepath"

	"github.com/golbinski/kalka/internal/api"
	"github.com/golbinski/kalka/internal/config"
	"github.com/golbinski/kalka/internal/core"
	"github.com/golbinski/kalka/internal/doctor"
	"github.com/golbinski/kalka/internal/identity"
)

// The Trash, the earlier copies and a blueprint folder that is gone (spec
// 13, 14.2).
func (d *Daemon) mountTrash(mux *http.ServeMux) {
	q := func(r *http.Request, k string) string { return r.URL.Query().Get(k) }
	mux.HandleFunc("GET /api/trash", api.Get(http.StatusBadRequest, func(r *http.Request) (any, error) { return d.Trash(q(r, "team")) }))
	mux.HandleFunc("GET /api/trash/text", api.Get(http.StatusNotFound, func(r *http.Request) (any, error) { return d.TrashText(q(r, "id")) }))
	mux.HandleFunc("GET /api/copies", api.Get(http.StatusNotFound, func(r *http.Request) (any, error) { return d.EarlierCopies(q(r, "path")) }))
	mux.HandleFunc("GET /api/copies/text", api.Get(http.StatusNotFound, func(r *http.Request) (any, error) { return d.EarlierText(q(r, "path"), q(r, "date")) }))

	type ask struct {
		ID     string `json:"id"`
		Path   string `json:"path"`
		Date   string `json:"date"`
		Folder string `json:"folder"`
	}
	post := func(f func(ask) (any, error)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var in ask
			err := api.ReadBody(r, &in)
			var out any
			if err == nil {
				out, err = f(in)
			}
			if err != nil {
				api.Fail(w, http.StatusConflict, err)
				return
			}
			api.WriteJSON(w, http.StatusOK, out)
		}
	}
	mux.HandleFunc("POST /api/trash/restore", post(func(in ask) (any, error) { return d.TrashRestore(in.ID) }))
	mux.HandleFunc("POST /api/trash/delete", post(func(in ask) (any, error) { return map[string]string{"deleted": in.ID}, d.TrashDelete(in.ID) }))
	mux.HandleFunc("POST /api/copies/restore", post(func(in ask) (any, error) { return d.EarlierRestore(in.Path, in.Date) }))
	mux.HandleFunc("POST /api/folder/look", post(func(ask) (any, error) { d.Look(); return d.State(), nil }))
	mux.HandleFunc("POST /api/folder/use", post(func(in ask) (any, error) { return d.State(), d.ChooseFolder(in.Folder) }))
}

// CopiesProbe is doctor's look at the copies, for the settings in dir.
func CopiesProbe(dir string) func() (string, error) {
	return func() (string, error) {
		st, err := LoadState(dir)
		if err != nil {
			return "", err
		}
		days := st.KeepDays()
		if days == core.KeepOff {
			return "", nil
		}
		copies, err := config.CopiesDir()
		if err == nil {
			err = doctor.CanMake(copies)
		}
		if days == core.KeepForever {
			return "forever", err
		}
		return counted(days, "day", "days"), err
	}
}

// ChooseFolder makes dir, which has to be there, the blueprint folder.
func (d *Daemon) ChooseFolder(dir string) error {
	if !filepath.IsAbs(dir) {
		return errors.New("folder must be an absolute path")
	}
	if err := d.UseFolder(dir); err != nil {
		return err
	}
	return config.SetFolder(d.dir, dir)
}

// KeyGoneHandler serves the page of a computer whose key is gone (spec
// 8.1): the status says so, and POST /api/key takes a key file's content
// or makes a new key. done hears when there is a key.
func KeyGoneHandler(token string, port func() string, dir, copiesDir string, c *config.Config, done chan<- struct{}) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/status", func(w http.ResponseWriter, _ *http.Request) {
		api.WriteJSON(w, http.StatusOK, map[string]any{"setup": true, "key_gone": true, "email": c.Email, "teams": core.KeyTeams(c.Folder, c.Email)})
	})
	mux.HandleFunc("POST /api/key", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Key string `json:"key"`
			New bool   `json:"new"`
		}
		err := api.ReadBody(r, &in)
		if err == nil && in.New {
			_, err = identity.Create(dir, copiesDir)
		} else if err == nil {
			_, err = identity.Take(dir, copiesDir, []byte(in.Key))
		}
		if err != nil {
			api.Fail(w, http.StatusBadRequest, err)
			return
		}
		api.WriteJSON(w, http.StatusOK, map[string]bool{"saved": true})
		select {
		case done <- struct{}{}:
		default:
		}
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		api.Fail(w, http.StatusServiceUnavailable, identity.ErrGone)
	})
	return gate{token: token, port: port}.wrap(mux)
}

// Trash lists what can be brought back in a scope.
func (c *Client) Trash(ctx context.Context, team string) ([]core.TrashItem, error) {
	var v []core.TrashItem
	return v, c.do(ctx, http.MethodGet, "/api/trash"+scopeQuery(team), nil, &v)
}

// TrashText reads a text in the Trash.
func (c *Client) TrashText(ctx context.Context, id string) (core.TrashText, error) {
	var v core.TrashText
	return v, c.do(ctx, http.MethodGet, "/api/trash/text?id="+url.QueryEscape(id), nil, &v)
}

// TrashRestore brings one thing back.
func (c *Client) TrashRestore(ctx context.Context, id string) (core.Restored, error) {
	var v core.Restored
	return v, c.do(ctx, http.MethodPost, "/api/trash/restore", map[string]string{"id": id}, &v)
}

// TrashDelete deletes one thing for good.
func (c *Client) TrashDelete(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodPost, "/api/trash/delete", map[string]string{"id": id}, &json.RawMessage{})
}

// EarlierCopies lists the earlier copies of a document.
func (c *Client) EarlierCopies(ctx context.Context, path string) (core.EarlierCopies, error) {
	var v core.EarlierCopies
	return v, c.do(ctx, http.MethodGet, "/api/copies?path="+url.QueryEscape(path), nil, &v)
}

// EarlierRestore puts an earlier copy back into its document.
func (c *Client) EarlierRestore(ctx context.Context, path, date string) (core.Restored, error) {
	var v core.Restored
	return v, c.do(ctx, http.MethodPost, "/api/copies/restore", map[string]string{"path": path, "date": date}, &v)
}
