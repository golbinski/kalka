package daemon

// Project folders (spec 14.1): documents kept with the code, read only.
// `kalka open` serves a page over one on its own; the daemon answers for
// those opened from the app under /p/<id>/api/, beside its own requests,
// and remembers them in state.yaml.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/golbinski/kalka/internal/api"
	"github.com/golbinski/kalka/internal/core"
	"github.com/golbinski/kalka/internal/reads"
	"github.com/golbinski/kalka/internal/resolve"
	"github.com/golbinski/kalka/samples"
)

// ProjectOptions configure the page over a project folder.
type ProjectOptions struct {
	// Dir is the project folder.
	Dir string
	// ConfigDir, when set, is where plugin answers are cached; the folder
	// is never written.
	ConfigDir string
	// Plugins resolve trace references; nil means none.
	Plugins resolve.Plugins
	// Source, when set, is where the folder was read from.
	Source *core.ProjectSource
	// OpenExternal opens a link in the system browser.
	OpenExternal func(url string) error
	About        About
	Log          io.Writer
}

// ErrNoPlans: a folder that was read from elsewhere holds no document of
// kalka's.
var ErrNoPlans = errors.New("there are no plans in the folder")

// NewProject prepares the page over a project folder. It takes no lock:
// any number of project pages run beside a daemon.
func NewProject(o ProjectOptions) (*Daemon, error) {
	n, err := core.OpenProject(o.Dir, core.Options{ConfigDir: o.ConfigDir, Plugins: o.Plugins, Log: o.Log})
	if err != nil {
		return nil, err
	}
	if o.Source != nil {
		if !n.HasDocuments() {
			return nil, ErrNoPlans
		}
		n.SetProjectSource(*o.Source)
	}
	if isSamples(o.ConfigDir, o.Dir) {
		n.SetSamples()
	}
	tok := make([]byte, 32)
	_, _ = rand.Read(tok)
	opts := Options{OpenExternal: o.OpenExternal, About: o.About}
	opts.Options = core.Options{ConfigDir: o.ConfigDir, Plugins: o.Plugins}
	return &Daemon{Node: n, opts: opts, dir: o.ConfigDir, token: hex.EncodeToString(tok)}, nil
}

// ServeProject serves the project's page on ln until ctx ends.
func (d *Daemon) ServeProject(ctx context.Context, ln net.Listener) error {
	d.apiAddr = ln.Addr().String()
	reqCtx, endRequests := context.WithCancel(context.Background())
	hs := &http.Server{Handler: d.Handler(), ReadHeaderTimeout: 10 * time.Second,
		BaseContext: func(net.Listener) context.Context { return reqCtx }}
	hs.RegisterOnShutdown(endRequests)
	go func() { _ = hs.Serve(ln) }()
	err := d.Node.RunProject(ctx)
	sctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if hs.Shutdown(sctx) != nil {
		_ = hs.Close()
	}
	return err
}

// projectRoutes are the requests of a project's page: the reads, and
// opening a link in the system browser, which changes nothing here.
func (d *Daemon) projectRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+openExternal, d.apiOpenExternal)
	mux.Handle("/api/", api.ReadOnly(reads.API{Node: d.Node, About: d.opts.About}))
	return mux
}

const openExternal = "/api/open-external"

// ProjectPath starts the path of every request about a project folder that
// the app opened: /p/<id>/api/….
const ProjectPath = "/p/"

// ProjectID names a project folder in an address: the same after a restart,
// and saying nothing about where the folder is.
func ProjectID(dir string) string {
	h := sha256.Sum256([]byte(dir))
	return hex.EncodeToString(h[:6])
}

// openFolder is a project folder the daemon reads.
type openFolder struct {
	api  http.Handler
	ctx  context.Context // ends when the folder is closed
	stop context.CancelFunc
}

// projectAlive is how often the daemon looks whether an open project folder
// is still there.
var projectAlive = 2 * time.Second

// answerProject answers a request about a project folder. The path has to
// be plain: one with ".." names no folder's request.
func (d *Daemon) answerProject(w http.ResponseWriter, r *http.Request) {
	id, rest, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, ProjectPath), "/")
	if p := strings.TrimSuffix(r.URL.Path, "/"); path.Clean(p) != p || !strings.HasPrefix(rest, "api/") {
		api.Fail(w, http.StatusNotFound, errors.New("no such API endpoint"))
		return
	}
	f, err := d.projectFolder(id)
	if err != nil {
		code := http.StatusInternalServerError
		switch core.KindOf(err) {
		case core.KindProjectUnknown:
			code = http.StatusNotFound
		case core.KindProjectGone:
			code = http.StatusGone
		}
		api.Fail(w, code, err)
		return
	}
	// The event stream ends with the folder, so the page learns of it.
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	defer context.AfterFunc(f.ctx, cancel)()
	http.StripPrefix(ProjectPath+id, f.api).ServeHTTP(w, r.WithContext(ctx))
}

// projectFolder is the open folder with an id, opened now when the id is of
// a remembered one.
func (d *Daemon) projectFolder(id string) (*openFolder, error) {
	known := d.Projects()
	i := slices.IndexFunc(known, func(p ProjectView) bool { return p.ID == id })
	if i < 0 {
		return nil, &core.Error{Kind: core.KindProjectUnknown, Msg: "kalka does not know this project folder: open it again"}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	dir := known[i].Dir
	if !isDir(dir) {
		d.closeProject(id)
		return nil, &core.Error{Kind: core.KindProjectGone, Msg: "the folder " + dir + " is not there"}
	}
	if f := d.projects[id]; f != nil {
		return f, nil
	}
	if d.work == nil {
		return nil, errors.New("kalka is not running")
	}
	n, err := core.OpenProject(dir, core.Options{ConfigDir: d.dir, Plugins: d.opts.Plugins, Log: d.opts.Log})
	if err != nil {
		return nil, err
	}
	if isSamples(d.dir, dir) {
		n.SetSamples()
	}
	f := &openFolder{api: api.ReadOnly(reads.API{Node: n, About: d.opts.About})}
	f.ctx, f.stop = context.WithCancel(d.work)
	if d.projects == nil {
		d.projects = map[string]*openFolder{}
	}
	d.projects[id] = f
	alive := projectAlive
	go func() { _ = n.RunProject(f.ctx) }()
	go func() {
		// The page has one stream, the daemon's: a browser allows six
		// connections to one address, and a second for each tab would use
		// them up.
		ch, done := n.Bus().Watch()
		defer done()
		t := time.NewTicker(alive)
		defer t.Stop()
		for {
			select {
			case <-f.ctx.Done():
				return
			case e := <-ch:
				if isDir(dir) {
					d.tellProject(id, e)
					continue
				}
			case <-t.C:
				if isDir(dir) {
					continue
				}
			}
			d.mu.Lock()
			if d.projects[id] == f {
				d.closeProject(id)
			}
			d.mu.Unlock()
			return
		}
	}()
	return f, nil
}

// ProjectEvent is what happened in an open project folder, for the pages
// that show it. The type is an event's own, or "gone".
type ProjectEvent struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Data any    `json:"data,omitempty"`
}

func (d *Daemon) tellProject(id string, e core.BusEvent) {
	d.Bus().Publish(core.BusEvent{Type: "project", Data: ProjectEvent{ID: id, Type: e.Type, Data: e.Data}})
}

// closeProject stops reading a folder; d.mu is held.
func (d *Daemon) closeProject(id string) {
	if f := d.projects[id]; f != nil {
		f.stop()
		delete(d.projects, id)
		d.tellProject(id, core.BusEvent{Type: "gone"})
	}
}

// isSamples: dir is where kalka unpacks its samples (spec 12.1).
func isSamples(configDir, dir string) bool {
	if configDir == "" {
		return false
	}
	a, err := os.Stat(samples.Folder(configDir))
	if err != nil {
		return false
	}
	b, err := os.Stat(dir)
	return err == nil && os.SameFile(a, b)
}

func isDir(dir string) bool {
	st, err := os.Stat(dir)
	return err == nil && st.IsDir()
}

// ProjectView is a project folder as the switcher lists it.
type ProjectView struct {
	// ID names the folder in the app's addresses: #/p/<id>/.
	ID   string `json:"id"`
	Dir  string `json:"dir"`
	Name string `json:"name"`
	// Missing: the folder is gone or is no folder any more.
	Missing bool `json:"missing,omitempty"`
}

// maxProjects is how many project folders the switcher remembers.
const maxProjects = 10

// Projects are the project folders opened from the app, the latest first.
func (d *Daemon) Projects() []ProjectView {
	d.set.mu.Lock()
	dirs := slices.Clone(d.set.st.Projects)
	d.set.mu.Unlock()
	out := []ProjectView{}
	for _, dir := range dirs {
		out = append(out, ProjectView{ID: ProjectID(dir), Dir: dir, Name: filepath.Base(dir), Missing: !isDir(dir)})
	}
	return out
}

// OpenProject remembers dir at the top of the list, and returns its id.
func (d *Daemon) OpenProject(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		abs = real
	}
	if !isDir(abs) {
		return "", fmt.Errorf("%s is not a folder", dir)
	}
	if err := d.setProjects(func(l []string) []string {
		l = append([]string{abs}, slices.DeleteFunc(l, func(p string) bool { return p == abs })...)
		return l[:min(len(l), maxProjects)]
	}); err != nil {
		return "", err
	}
	return ProjectID(abs), nil
}

// ForgetProject drops dir from the remembered list.
func (d *Daemon) ForgetProject(dir string) error {
	return d.setProjects(func(l []string) []string { return slices.DeleteFunc(l, func(p string) bool { return p == dir }) })
}

// setProjects changes the remembered list, and closes what it dropped.
func (d *Daemon) setProjects(change func([]string) []string) error {
	d.set.mu.Lock()
	st := d.set.st
	st.Projects = change(slices.Clone(st.Projects))
	err := saveState(d.dir, st)
	if err == nil {
		d.set.st = st
	}
	d.set.mu.Unlock()
	if err != nil {
		return err
	}
	keep := map[string]bool{}
	for _, dir := range st.Projects {
		keep[ProjectID(dir)] = true
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for id := range d.projects {
		if !keep[id] {
			d.closeProject(id)
		}
	}
	return nil
}

func (d *Daemon) mountProjects(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/projects", func(w http.ResponseWriter, _ *http.Request) {
		api.WriteJSON(w, http.StatusOK, d.Projects())
	})
	mux.HandleFunc("POST /api/projects", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Dir    string `json:"dir"`
			Forget bool   `json:"forget,omitempty"`
		}
		if err := api.ReadBody(r, &req); err != nil || req.Dir == "" {
			api.Fail(w, http.StatusBadRequest, errors.New("name the folder: {\"dir\": …}"))
			return
		}
		if req.Forget {
			if err := d.ForgetProject(req.Dir); err != nil {
				api.Fail(w, http.StatusInternalServerError, err)
				return
			}
			api.WriteJSON(w, http.StatusOK, d.Projects())
			return
		}
		id, err := d.OpenProject(req.Dir)
		if err != nil {
			api.Fail(w, http.StatusBadRequest, err)
			return
		}
		api.WriteJSON(w, http.StatusOK, map[string]string{"id": id})
	})
}
