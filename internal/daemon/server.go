package daemon

import (
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/afri-bit/truss/internal/api"
	"github.com/afri-bit/truss/internal/registry"
	"github.com/afri-bit/truss/internal/runs"
	"github.com/afri-bit/truss/internal/webui"
)

// defaultRunLimit bounds a run listing that names no limit.
const defaultRunLimit = 100

// handler returns the daemon's HTTP surface: the API under /api/v1 and
// TRUSS Desktop everywhere else.
//
// Two checks protect the API, because any local web page can send requests
// to a loopback port. Every API call must carry the token from the endpoint
// file, which only the user can read; and the Host header must name this
// machine, which defeats DNS rebinding.
func (d *Daemon) handler() http.Handler {
	mux := http.NewServeMux()
	route := func(pattern string, h func(http.ResponseWriter, *http.Request) error) {
		method, path, _ := strings.Cut(pattern, " ")
		mux.HandleFunc(method+" "+api.Prefix+path, func(w http.ResponseWriter, r *http.Request) {
			if !d.authorized(r) { // already checked in front of the mux; kept as a second lock
				writeError(w, http.StatusUnauthorized, api.CodeUnauthorized, "missing or wrong access token")
				return
			}
			d.answer(w, r, h)
		})
	}
	route("GET /status", d.getStatus)
	route("GET /metrics", d.getMetrics)
	route("POST /shutdown", d.postShutdown)
	// A flow is served under /flows and, as released, under /pipelines: one
	// table, so the two cannot differ (ADR 0030). The JSON keeps its names.
	for _, base := range []string{"/flows", "/pipelines"} {
		route("GET "+base, d.listPipelines)
		route("POST "+base, d.registerPipeline)
		route("GET "+base+"/{name}", d.getPipeline)
		route("DELETE "+base+"/{name}", d.unregisterPipeline)
		route("POST "+base+"/{name}/pause", d.pausePipeline(true))
		route("POST "+base+"/{name}/resume", d.pausePipeline(false))
		route("POST "+base+"/{name}/runs", d.triggerRun)
	}
	route("GET /fs", d.browse)
	route("GET /runs", d.listRuns)
	route("GET /runs/{id}", d.getRun)
	route("POST /runs/{id}/cancel", d.cancelRun)
	route("GET /runs/{id}/log", d.getRunLog)
	route("POST /runs", d.createTrackedRun)
	route("POST /runs/{id}/steps", d.reportStep)
	route("POST /runs/{id}/log", d.appendRunLog)
	route("POST /runs/{id}/finish", d.finishTrackedRun)
	// Any other path under /api, of any version, is an API 404 with a code.
	mux.HandleFunc("/api", unknownEndpoint)
	mux.HandleFunc("/api/", unknownEndpoint)
	mux.Handle("/", http.FileServerFS(webui.Files()))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !localHost(r.Host) {
			writeError(w, http.StatusForbidden, api.CodeForbiddenHost, "this daemon only answers requests addressed to this machine")
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		w.Header().Set("Cache-Control", "no-store")
		// Everything under /api/ needs the token before the mux looks at the
		// path, so a caller without it cannot tell a route from a typo, and a
		// path the mux would redirect is not answered either.
		if underAPI(r.URL.Path) && !d.authorized(r) {
			writeError(w, http.StatusUnauthorized, api.CodeUnauthorized, "missing or wrong access token")
			return
		}
		mux.ServeHTTP(w, r)
	})
}

// answer runs an API handler and turns the error it returns into the coded
// answer. An error that no code maps is logged with its cause and answered
// without it.
func (d *Daemon) answer(w http.ResponseWriter, r *http.Request, h func(http.ResponseWriter, *http.Request) error) {
	tw := &trackWriter{ResponseWriter: w}
	err := h(tw, r)
	if err == nil {
		return
	}
	// Once the answer has begun, an error is a failed write (the client went
	// away): there is nothing to report and no second answer to give.
	if tw.wrote {
		return
	}
	p := problemFor(err)
	if p.status == http.StatusInternalServerError {
		// %q: the path and the error text can hold control characters.
		d.logf("api %s %q: %q", r.Method, r.URL.Path, err.Error())
	}
	if r.Context().Err() != nil {
		return // nobody is left to answer
	}
	writeError(w, p.status, p.code, p.msg)
}

func unknownEndpoint(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, api.CodeUnknownEndpoint, "no such API endpoint")
}

// trackWriter records whether a handler began its answer, so that a failed
// write is not followed by a second one.
type trackWriter struct {
	http.ResponseWriter
	wrote bool
}

func (t *trackWriter) WriteHeader(code int) {
	t.wrote = true
	t.ResponseWriter.WriteHeader(code)
}

func (t *trackWriter) Write(b []byte) (int, error) {
	t.wrote = true
	return t.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the real writer.
func (t *trackWriter) Unwrap() http.ResponseWriter { return t.ResponseWriter }

// underAPI reports whether a request path belongs to the API, whatever its
// version. The path is cleaned first, as the mux does before it redirects,
// so //api/v1/x and /./api/v1/x count.
func underAPI(p string) bool {
	p = path.Clean("/" + p)
	return p == "/api" || strings.HasPrefix(p, "/api/")
}

func (d *Daemon) authorized(r *http.Request) bool {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return ok && subtle.ConstantTimeCompare([]byte(token), []byte(d.endpoint.Token)) == 1
}

func localHost(hostport string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = hostport
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// problem is how an error is answered: the HTTP status, a stable code chosen
// here (never built from the error text) and a message.
type problem struct {
	status int
	code   string
	msg    string
}

// problemFor maps an error to its answer. The message of an error nothing
// maps stays out of the answer: it can carry paths and system text, and goes
// to the daemon log instead.
func problemFor(err error) problem {
	var invalid *invalidError
	var bad *badRequestError
	var coded *statusError
	var tooBig *http.MaxBytesError
	answer := func(status int, code string) problem { return problem{status, code, err.Error()} }
	switch {
	case errors.Is(err, registry.ErrNotFound), errors.Is(err, runs.ErrNotFound):
		return answer(http.StatusNotFound, api.CodeNotFound)
	case errors.Is(err, registry.ErrExists):
		return answer(http.StatusConflict, api.CodeAlreadyExists)
	case errors.Is(err, runs.ErrClosed):
		return answer(http.StatusServiceUnavailable, api.CodeShuttingDown)
	case errors.Is(err, runs.ErrConflict):
		return answer(http.StatusConflict, api.CodeConflict)
	case errors.Is(err, runs.ErrInvalid):
		return answer(http.StatusBadRequest, api.CodeBadRequest)
	case errors.Is(err, runs.ErrTooLarge), errors.As(err, &tooBig):
		return answer(http.StatusRequestEntityTooLarge, api.CodeTooLarge)
	case errors.As(err, &invalid):
		return answer(http.StatusUnprocessableEntity, api.CodeInvalidFlow)
	case errors.As(err, &bad):
		return answer(http.StatusBadRequest, api.CodeBadRequest)
	case errors.As(err, &coded):
		return problem{coded.status, coded.code, coded.msg}
	}
	return problem{http.StatusInternalServerError, api.CodeInternal, "internal error"}
}

type badRequestError struct{ msg string }

func (e *badRequestError) Error() string { return e.msg }

func badRequest(format string, args ...any) error {
	return &badRequestError{fmt.Sprintf(format, args...)}
}

// writeJSON answers with v. It encodes first, so a value that cannot be
// encoded is an error before any header is sent and becomes a logged 500.
func writeJSON(w http.ResponseWriter, status int, v any) error {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(v); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, err := w.Write(buf.Bytes())
	return err
}

// base returns the writer a handler was given by net/http. http.MaxBytesReader
// must see that one: it asks the connection to close through a method only
// net/http's own writer has.
func base(w http.ResponseWriter) http.ResponseWriter {
	if u, ok := w.(interface{ Unwrap() http.ResponseWriter }); ok {
		return u.Unwrap()
	}
	return w
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	_ = writeJSON(w, status, api.Error{Message: msg, Code: code})
}

// getMetrics returns the latest resource sample (spec 015).
func (d *Daemon) getMetrics(w http.ResponseWriter, _ *http.Request) error {
	return writeJSON(w, http.StatusOK, d.metrics.Snapshot())
}

func (d *Daemon) getStatus(w http.ResponseWriter, _ *http.Request) error {
	running, queued := d.runs.Counts()
	return writeJSON(w, http.StatusOK, api.Status{
		Version:         d.opts.Version,
		PID:             d.endpoint.PID,
		StartedAt:       d.endpoint.StartedAt,
		Home:            string(d.opts.Home),
		Address:         d.endpoint.Address,
		Pipelines:       len(d.registry.List()),
		RunningRuns:     running,
		QueuedRuns:      queued,
		MaxParallelRuns: d.runs.MaxParallel(),
	})
}

func (d *Daemon) postShutdown(w http.ResponseWriter, _ *http.Request) error {
	w.WriteHeader(http.StatusNoContent)
	d.Stop()
	return nil
}

func (d *Daemon) listPipelines(w http.ResponseWriter, _ *http.Request) error {
	list := []api.Pipeline{}
	shown := d.names()
	for _, e := range d.registry.List() {
		list = append(list, d.viewAs(e, shown))
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	return writeJSON(w, http.StatusOK, list)
}

func (d *Daemon) registerPipeline(w http.ResponseWriter, r *http.Request) error {
	var req api.RegisterRequest
	if err := readJSON(w, r, &req); err != nil {
		return err
	}
	if !filepath.IsAbs(req.Path) {
		return badRequest("path must be absolute, got %q", req.Path)
	}
	path := filepath.Clean(req.Path)
	def, _, err := readDefinition(path)
	if err != nil {
		return &invalidError{err}
	}
	// Without --name, a file that is registered is that registration, whatever
	// name it carries or shows: no clash over a name, no second registration.
	if req.Name == "" {
		if held, ok := d.registry.ByPath(path); ok {
			return writeJSON(w, http.StatusCreated, d.view(held))
		}
	}
	name := req.Name
	if name == "" {
		name = def.Name
		if registry.CheckName(name) != nil {
			return badRequest("flow name %q cannot be used as a registration name; choose one with --name", name)
		}
	} else if err := registry.CheckName(name); err != nil {
		return badRequest("%s", err.Error())
	}
	// A name that already answers to this file is that registration, shown
	// under a name the file gave it; any other holder of the name is a clash.
	if held, ok := d.lookup(name); ok {
		if held.Path != path {
			return fmt.Errorf("%w: %q is %s", registry.ErrExists, name, held.Path)
		}
		// Registering again under the registered name, with --name, keeps that
		// name from now on (a registration made before names followed files).
		if req.Name != "" && held.Name == req.Name && !held.Chosen {
			var err error
			if held, err = d.registry.SetChosen(held.Name); err != nil {
				return err
			}
		}
		return writeJSON(w, http.StatusCreated, d.view(held))
	}
	add := d.registry.Add
	if req.Name != "" {
		add = d.registry.AddChosen
	}
	now := d.opts.Now()
	e, err := add(name, path, now)
	if err != nil {
		return err
	}
	// Two requests for one file can both get here; only the one that created
	// the registration says so.
	if e.Name == name && e.RegisteredAt.Equal(now) {
		d.refresh(d.opts.Now())
		d.logf("flow %s: registered %s", e.Name, e.Path)
	}
	return writeJSON(w, http.StatusCreated, d.view(e))
}

func (d *Daemon) entry(r *http.Request) (registry.Entry, error) {
	return d.find(r.PathValue("name"))
}

func (d *Daemon) getPipeline(w http.ResponseWriter, r *http.Request) error {
	e, err := d.entry(r)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, d.view(e))
}

func (d *Daemon) unregisterPipeline(w http.ResponseWriter, r *http.Request) error {
	e, err := d.entry(r)
	if err != nil {
		return err
	}
	if err := d.registry.Remove(e.Name); err != nil {
		return err
	}
	d.refresh(d.opts.Now())
	d.logf("flow %s: unregistered", e.Name)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (d *Daemon) pausePipeline(paused bool) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		held, err := d.entry(r)
		if err != nil {
			return err
		}
		e, err := d.registry.SetPaused(held.Name, paused)
		if err != nil {
			return err
		}
		// A resumed schedule counts from now: times that passed while it was
		// paused are not missed runs.
		d.refresh(d.opts.Now())
		d.logf("flow %s: paused=%t", e.Name, paused)
		return writeJSON(w, http.StatusOK, d.view(e))
	}
}

func (d *Daemon) triggerRun(w http.ResponseWriter, r *http.Request) error {
	e, err := d.entry(r)
	if err != nil {
		return err
	}
	run, err := d.submit(e.Name, api.TriggerManual, time.Time{})
	if err != nil {
		return err
	}
	d.logf("flow %s: manual trigger -> run %s (%s)", e.Name, run.ID, run.Status)
	return writeJSON(w, http.StatusAccepted, showRun(d.names(), run))
}

func (d *Daemon) listRuns(w http.ResponseWriter, r *http.Request) error {
	limit := defaultRunLimit
	if text := r.URL.Query().Get("limit"); text != "" {
		n, err := strconv.Atoi(text)
		if err != nil || n < 1 {
			return badRequest("limit must be a whole number of at least 1")
		}
		limit = n
	}
	var names []string
	// ?flow= is the name of v0.4.0; ?pipeline= stays (ADR 0030).
	q := r.URL.Query()
	name := q.Get("flow")
	if old := q.Get("pipeline"); name == "" {
		name = old
	} else if old != "" && old != name {
		return badRequest("flow and pipeline name different flows; use flow")
	}
	if name != "" {
		names = d.historyNames(name)
	}
	shown := d.names()
	list := d.runs.ListFor(names, limit)
	for i := range list {
		list[i] = showRun(shown, list[i])
	}
	return writeJSON(w, http.StatusOK, list)
}

func (d *Daemon) getRun(w http.ResponseWriter, r *http.Request) error {
	run, err := d.runs.Get(r.PathValue("id"))
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, showRun(d.names(), run))
}

func (d *Daemon) cancelRun(w http.ResponseWriter, r *http.Request) error {
	run, err := d.runs.Cancel(r.PathValue("id"))
	if err != nil {
		return err
	}
	d.logf("run %s: cancel requested", run.ID)
	return writeJSON(w, http.StatusOK, showRun(d.names(), run))
}

func (d *Daemon) getRunLog(w http.ResponseWriter, r *http.Request) error {
	var offset int64
	if text := r.URL.Query().Get("offset"); text != "" {
		n, err := strconv.ParseInt(text, 10, 64)
		if err != nil || n < 0 {
			return badRequest("offset must be a whole number of at least 0")
		}
		offset = n
	}
	data, next, status, err := d.runs.Log(r.PathValue("id"), offset)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set(api.HeaderLogOffset, strconv.FormatInt(next, 10))
	w.Header().Set(api.HeaderRunStatus, status)
	// The log is served as plain text with nosniff, so a browser never renders it.
	_, err = w.Write(data) // #nosec G705
	return err
}

// maxJSONBody bounds the JSON bodies of the tracking endpoints. A run of the
// largest allowed size (api.MaxTrackedSteps steps) fits well within it.
const maxJSONBody = 1 << 20

// readJSON decodes a request body into v. A body over maxJSONBody is a 413
// and an unreadable one a 400.
func readJSON(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(base(w), r.Body, maxJSONBody))
	if err := dec.Decode(v); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return err
		}
		return badRequest("read request: %s", err.Error())
	}
	return nil
}

func (d *Daemon) createTrackedRun(w http.ResponseWriter, r *http.Request) error {
	var req api.CreateRunRequest
	if err := readJSON(w, r, &req); err != nil {
		return err
	}
	run, err := d.runs.Track(req.Pipeline, req.Steps)
	if err != nil {
		return err
	}
	d.logf("flow %s: tracked local run %s started", run.Pipeline, run.ID)
	return writeJSON(w, http.StatusCreated, showRun(d.names(), run))
}

func (d *Daemon) reportStep(w http.ResponseWriter, r *http.Request) error {
	var u api.StepUpdate
	if err := readJSON(w, r, &u); err != nil {
		return err
	}
	run, err := d.runs.TrackStep(r.PathValue("id"), u)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, showRun(d.names(), run))
}

func (d *Daemon) appendRunLog(w http.ResponseWriter, r *http.Request) error {
	offset, err := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
	if err != nil || offset < 0 {
		return badRequest("offset must be a whole number of at least 0")
	}
	data, err := io.ReadAll(http.MaxBytesReader(base(w), r.Body, api.MaxLogChunk))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return err
		}
		return badRequest("read request: %s", err.Error())
	}
	next, status, err := d.runs.TrackLog(r.PathValue("id"), offset, data)
	if err != nil {
		return err
	}
	w.Header().Set(api.HeaderLogOffset, strconv.FormatInt(next, 10))
	w.Header().Set(api.HeaderRunStatus, status)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (d *Daemon) finishTrackedRun(w http.ResponseWriter, r *http.Request) error {
	var req api.FinishRequest
	if err := readJSON(w, r, &req); err != nil {
		return err
	}
	run, err := d.runs.TrackFinish(r.PathValue("id"), req.Status, req.Reason)
	if err != nil {
		return err
	}
	d.logf("run %s: tracked local run %s", run.ID, run.Status)
	return writeJSON(w, http.StatusOK, showRun(d.names(), run))
}
