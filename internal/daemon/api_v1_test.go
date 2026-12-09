package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/afri-bit/truss/internal/api"
	"github.com/afri-bit/truss/internal/home"
	"github.com/afri-bit/truss/internal/registry"
	"github.com/afri-bit/truss/internal/runs"
)

// noRedirects shows a redirect as the answer it is, instead of following it.
var noRedirects = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// reply is one answer of the daemon, read whole.
type reply struct {
	status int
	body   []byte
}

// code returns the "code" of an error body, or "" if there is none.
func (r reply) code(t *testing.T) string {
	t.Helper()
	var e struct {
		Error string  `json:"error"`
		Code  *string `json:"code"`
	}
	if err := json.Unmarshal(r.body, &e); err != nil || e.Error == "" || e.Code == nil {
		t.Fatalf("status %d: body %q is not {error, code}", r.status, r.body)
	}
	return *e.Code
}

// send makes one raw API call. token and host default to the daemon's own.
func send(t *testing.T, d *Daemon, method, path, body, token, host string) reply {
	t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, "http://"+d.Endpoint().Address+path, rd)
	if err != nil {
		t.Fatal(err)
	}
	if token != "-" {
		switch token {
		case "":
			token = d.Endpoint().Token
		case "~": // "Bearer " with nothing after it
			token = ""
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if host != "" {
		req.Host = host
	}
	resp, err := noRedirects.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, _ := io.ReadAll(resp.Body)
	return reply{resp.StatusCode, data}
}

func raw(t *testing.T, d *Daemon, method, path, body string) reply {
	t.Helper()
	return send(t, d, method, path, body, "", "")
}

// FR-001, FR-002: every flows path answers exactly as its pipelines path.
func TestAPI_FlowsPathsAnswerLikePipelinesPaths(t *testing.T) {
	d, _ := boot(t, home.Dir(t.TempDir()), nil)
	file := writeDefinition(t, t.TempDir(), "hello.yaml", helloDefinition)
	reg, _ := json.Marshal(api.RegisterRequest{Path: file})

	if r := raw(t, d, "POST", api.Prefix+"/flows", string(reg)); r.status != http.StatusCreated {
		t.Fatalf("register: %d %s", r.status, r.body)
	}
	for _, path := range []string{"", "/hello"} {
		old := raw(t, d, "GET", api.Prefix+"/pipelines"+path, "")
		now := raw(t, d, "GET", api.Prefix+"/flows"+path, "")
		if old.status != http.StatusOK || now.status != old.status || !bytes.Equal(now.body, old.body) {
			t.Errorf("GET %q: flows %d %s, pipelines %d %s", path, now.status, now.body, old.status, old.body)
		}
	}
	// The JSON keeps its released field names (decision 0021, point 3).
	if r := raw(t, d, "GET", api.Prefix+"/flows/hello", ""); !strings.Contains(string(r.body), `"name":"hello"`) {
		t.Errorf("flow body: %s", r.body)
	}
	for _, act := range []string{"pause", "resume"} {
		if r := raw(t, d, "POST", api.Prefix+"/flows/hello/"+act, ""); r.status != http.StatusOK {
			t.Errorf("%s: %d %s", act, r.status, r.body)
		}
	}
	for _, act := range []string{"pause", "resume"} {
		now := raw(t, d, "POST", api.Prefix+"/flows/hello/"+act, "")
		old := raw(t, d, "POST", api.Prefix+"/pipelines/hello/"+act, "")
		if now.status != http.StatusOK || old.status != now.status || !bytes.Equal(now.body, old.body) {
			t.Errorf("%s: flows %d %s, pipelines %d %s", act, now.status, now.body, old.status, old.body)
		}
	}
	if r := raw(t, d, "POST", api.Prefix+"/flows/hello/runs", ""); r.status != http.StatusAccepted {
		t.Fatalf("trigger: %d %s", r.status, r.body)
	}
	if r := raw(t, d, "DELETE", api.Prefix+"/flows/hello", ""); r.status != http.StatusNoContent {
		t.Fatalf("unregister: %d %s", r.status, r.body)
	}
	if r := raw(t, d, "GET", api.Prefix+"/pipelines/hello", ""); r.status != http.StatusNotFound {
		t.Errorf("after unregister through flows, pipelines/hello: %d", r.status)
	}
}

// FR-003: GET /runs takes ?flow= beside ?pipeline=.
func TestAPI_RunsFilterAcceptsFlowBesidePipeline(t *testing.T) {
	d, c := boot(t, home.Dir(t.TempDir()), nil)
	file := writeDefinition(t, t.TempDir(), "hello.yaml", helloDefinition)
	if _, err := c.Register(context.Background(), api.RegisterRequest{Path: file}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Trigger(context.Background(), "hello"); err != nil {
		t.Fatal(err)
	}
	awaitRuns(t, c, "hello", 1)

	byPipeline := raw(t, d, "GET", api.Prefix+"/runs?pipeline=hello", "")
	byFlow := raw(t, d, "GET", api.Prefix+"/runs?flow=hello", "")
	both := raw(t, d, "GET", api.Prefix+"/runs?flow=hello&pipeline=hello", "")
	if byFlow.status != 200 || !bytes.Equal(byFlow.body, byPipeline.body) || !bytes.Equal(both.body, byPipeline.body) {
		t.Errorf("flow %d %s, pipeline %d %s, both %d %s", byFlow.status, byFlow.body, byPipeline.status, byPipeline.body, both.status, both.body)
	}
	if r := raw(t, d, "GET", api.Prefix+"/runs?flow=a&pipeline=b", ""); r.status != 400 || r.code(t) != api.CodeBadRequest {
		t.Errorf("different values: %d %s", r.status, r.body)
	}
}

// FR-004, FR-005: every error has the message and a stable code.
func TestAPI_ErrorsCarryAStableCode(t *testing.T) {
	d, c := boot(t, home.Dir(t.TempDir()), nil)
	file := writeDefinition(t, t.TempDir(), "hello.yaml", helloDefinition)
	if _, err := c.Register(context.Background(), api.RegisterRequest{Path: file}); err != nil {
		t.Fatal(err)
	}
	other := writeDefinition(t, t.TempDir(), "other.yaml", helloDefinition)
	broken := writeDefinition(t, t.TempDir(), "broken.yaml", "version: \"1\"\nsteps: [")
	bad := func(p string) string { b, _ := json.Marshal(api.RegisterRequest{Path: p}); return string(b) }
	named := func(p string) string {
		b, _ := json.Marshal(api.RegisterRequest{Path: p, Name: "hello"})
		return string(b)
	}
	gone := url.QueryEscape(filepath.Join(t.TempDir(), "gone"))

	for _, tc := range []struct {
		name         string
		method, path string
		body         string
		status       int
		code         string
	}{
		{"relative path", "POST", "/flows", `{"path":"x.yaml"}`, 400, api.CodeBadRequest},
		{"unreadable body", "POST", "/flows", `{`, 400, api.CodeBadRequest},
		{"bad limit", "GET", "/runs?limit=0", "", 400, api.CodeBadRequest},
		{"unknown flow", "GET", "/flows/nope", "", 404, api.CodeNotFound},
		{"unknown flow, old path", "POST", "/pipelines/nope/runs", "", 404, api.CodeNotFound},
		{"unknown run", "GET", "/runs/nope", "", 404, api.CodeNotFound},
		{"unknown endpoint", "GET", "/nope", "", 404, api.CodeUnknownEndpoint},
		{"wrong method", "PUT", "/flows", "", 404, api.CodeUnknownEndpoint},
		{"name taken", "POST", "/flows", named(other), 409, api.CodeAlreadyExists},
		{"finish unknown run", "POST", "/runs/nope/finish", `{"status":"succeeded"}`, 404, api.CodeNotFound},
		{"invalid file", "POST", "/flows", bad(broken), 422, api.CodeInvalidFlow},
		{"missing file", "POST", "/flows", bad(filepath.Join(t.TempDir(), "missing.yaml")), 422, api.CodeInvalidFlow},
		{"missing directory", "GET", "/fs?path=" + gone, "", 404, api.CodeNotFound},
	} {
		r := raw(t, d, tc.method, api.Prefix+tc.path, tc.body)
		if r.status != tc.status || r.code(t) != tc.code {
			t.Errorf("%s: %d %s, want %d %s", tc.name, r.status, r.body, tc.status, tc.code)
		}
	}
}

// FR-004: the client hands the code to its caller.
func TestAPI_ClientExposesTheCode(t *testing.T) {
	_, c := boot(t, home.Dir(t.TempDir()), nil)
	_, err := c.Trigger(context.Background(), "nope")
	var se *api.StatusError
	if !errors.As(err, &se) || se.Status != http.StatusNotFound || se.Code != api.CodeNotFound {
		t.Fatalf("err = %#v", err)
	}
}

// FR-006: with no token or a foreign Host nothing is learned and nothing runs.
func TestAPI_NothingAnswersWithoutTheTokenOrALocalHost(t *testing.T) {
	d, c := boot(t, home.Dir(t.TempDir()), nil)
	file := writeDefinition(t, t.TempDir(), "hello.yaml", helloDefinition)
	reg, _ := json.Marshal(api.RegisterRequest{Path: file})

	var targets []string
	for _, prefix := range []string{"/pipelines", "/flows"} {
		targets = append(targets, prefix, prefix+"/hello", prefix+"/hello/pause", prefix+"/hello/resume", prefix+"/hello/runs", prefix+"/hello/bogus")
	}
	targets = append(targets, "/status", "/metrics", "/shutdown", "/fs", "/runs", "/runs/x", "/runs/x/log", "/runs/x/cancel", "/runs/x/steps", "/runs/x/finish", "/nope")
	for _, p := range targets {
		for _, m := range []string{"GET", "POST", "PUT", "DELETE"} {
			path := api.Prefix + p
			for name, token := range map[string]string{"none": "-", "wrong": "wrong", "empty": "~"} {
				r := send(t, d, m, path, string(reg), token, "")
				if r.status != http.StatusUnauthorized || r.code(t) != api.CodeUnauthorized {
					t.Errorf("%s %s, token %s: %d %s", m, path, name, r.status, r.body)
				}
			}
			if r := send(t, d, m, path, string(reg), "", "evil.example:7878"); r.status != http.StatusForbidden || r.code(t) != api.CodeForbiddenHost {
				t.Errorf("%s %s, foreign host: %d %s", m, path, r.status, r.body)
			}
		}
	}
	// The Host is checked before the token: a foreign Host without a token
	// is a 403, not a 401.
	if r := send(t, d, "GET", api.Prefix+"/status", "", "-", "evil.example:7878"); r.status != http.StatusForbidden || r.code(t) != api.CodeForbiddenHost {
		t.Errorf("foreign host, no token: %d %s", r.status, r.body)
	}
	// Anything under /api/ is behind the token, a version that does not exist
	// and a path the mux would redirect included.
	for _, p := range []string{"/api", "/api/"} {
		if r := raw(t, d, "GET", p, ""); r.status != 404 || r.code(t) != api.CodeUnknownEndpoint {
			t.Errorf("GET %s with the token: %d %s", p, r.status, r.body)
		}
	}
	if r := raw(t, d, "GET", "/api/v2/x", ""); r.status != 404 || r.code(t) != api.CodeUnknownEndpoint {
		t.Errorf("other version, with the token: %d %s", r.status, r.body)
	}
	for _, p := range []string{"/api/v2/x", "/api/", "/api/v1//status", "/api/v1/flows/x/../status", "//api/v1/status", "/./api/v1/flows", "/x/../api/v1/status"} {
		r := send(t, d, "GET", p, "", "-", "")
		if r.status != http.StatusUnauthorized {
			t.Errorf("GET %s without a token: %d", p, r.status)
		}
	}
	if list, err := c.Pipelines(context.Background()); err != nil || len(list) != 0 {
		t.Fatalf("something was registered or the daemon went away: %v %v", list, err)
	}
}

// FR-005, FR-007: a code is chosen in the daemon and the message of an
// internal error does not carry the cause.
func TestProblemFor_MapsEveryKnownErrorAndHidesTheRest(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{registry.ErrNotFound, 404, api.CodeNotFound},
		{fmt.Errorf("wrapped: %w", runs.ErrNotFound), 404, api.CodeNotFound},
		{registry.ErrExists, 409, api.CodeAlreadyExists},
		{runs.ErrConflict, 409, api.CodeConflict},
		{runs.ErrInvalid, 400, api.CodeBadRequest},
		{runs.ErrTooLarge, 413, api.CodeTooLarge},
		{&http.MaxBytesError{Limit: 1}, 413, api.CodeTooLarge},
		{runs.ErrClosed, 503, api.CodeShuttingDown},
		{badRequest("x"), 400, api.CodeBadRequest},
		{&invalidError{errors.New("x")}, 422, api.CodeInvalidFlow},
		{&statusError{http.StatusForbidden, api.CodeNotLocalPeer, "x"}, 403, api.CodeNotLocalPeer},
		{&statusError{http.StatusForbidden, api.CodePermissionDenied, "x"}, 403, api.CodePermissionDenied},
	} {
		p := problemFor(tc.err)
		if p.status != tc.status || p.code != tc.code {
			t.Errorf("%v: %d %s, want %d %s", tc.err, p.status, p.code, tc.status, tc.code)
		}
	}
	p := problemFor(errors.New("open /home/someone/.truss/registry.json: boom"))
	if p.status != 500 || p.code != api.CodeInternal || strings.Contains(p.msg, "someone") || strings.Contains(p.msg, "boom") {
		t.Errorf("internal error shows its cause: %+v", p)
	}
}

// FR-005: a code and its status are a promise. The literals are written out
// here and must match the documented table; changing one is a breaking
// change, not a refactor.
func TestAPI_CodesAreLocked(t *testing.T) {
	docs, err := os.ReadFile(filepath.Join("..", "..", "docs", "daemon-api.md"))
	if err != nil {
		t.Fatal(err)
	}
	spec, err := os.ReadFile(filepath.Join("..", "..", "specs", "035-daemon-api-v1", "spec.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		got    string
		code   string
		status int
	}{
		{api.CodeBadRequest, "bad_request", 400},
		{api.CodeUnauthorized, "unauthorized", 401},
		{api.CodeForbiddenHost, "forbidden_host", 403},
		{api.CodeNotLocalPeer, "not_local_peer", 403},
		{api.CodePermissionDenied, "permission_denied", 403},
		{api.CodeNotFound, "not_found", 404},
		{api.CodeUnknownEndpoint, "unknown_endpoint", 404},
		{api.CodeAlreadyExists, "already_exists", 409},
		{api.CodeConflict, "conflict", 409},
		{api.CodeTooLarge, "too_large", 413},
		{api.CodeInvalidFlow, "invalid_flow", 422},
		{api.CodeInternal, "internal", 500},
		{api.CodeShuttingDown, "shutting_down", 503},
	} {
		if tc.got != tc.code {
			t.Errorf("constant for %s is %q", tc.code, tc.got)
		}
		row := fmt.Sprintf("| `%s` | %d |", tc.code, tc.status)
		if !strings.Contains(string(docs), row) || !strings.Contains(string(spec), row) {
			t.Errorf("docs/daemon-api.md and spec 035 must both have the row %s", row)
		}
	}
}

// A register body over the limit is a 413 like any other, not a 400. It goes
// through the handler directly: no connection to reset, so no flake.
func TestAPI_OversizedRegisterBodyIsTooLarge(t *testing.T) {
	d, _ := boot(t, home.Dir(t.TempDir()), nil)
	body := `{"path":"/x","name":"` + strings.Repeat("a", maxJSONBody) + `"}`
	req := httptest.NewRequest("POST", api.Prefix+"/flows", strings.NewReader(body))
	req.Host = "127.0.0.1"
	req.Header.Set("Authorization", "Bearer "+d.Endpoint().Token)
	rec := httptest.NewRecorder()
	d.handler().ServeHTTP(rec, req)
	if r := (reply{rec.Code, rec.Body.Bytes()}); r.status != 413 || r.code(t) != api.CodeTooLarge {
		t.Errorf("%d %s", r.status, r.body)
	}
}

// FR-007: an error no code maps is answered without its cause and logged with it.
func TestAnswer_LogsTheCauseOfAnInternalErrorButDoesNotSendIt(t *testing.T) {
	var log bytes.Buffer
	d := &Daemon{opts: Options{Log: &log, Now: time.Now}}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/v1/status", nil)
	d.answer(rec, req, func(http.ResponseWriter, *http.Request) error {
		return errors.New("open /home/someone/.truss/x: boom\nforged line")
	})
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "someone") || !strings.Contains(rec.Body.String(), `"code":"internal"`) {
		t.Errorf("answer: %d %s", rec.Code, rec.Body)
	}
	got := log.String()
	if !strings.Contains(got, "/home/someone/.truss/x: boom") || strings.Count(got, "\n") != 1 {
		t.Errorf("log: %q", got)
	}
}

// A write that failed after the answer began is not answered a second time.
func TestAnswer_DoesNotAnswerTwiceAfterAFailedWrite(t *testing.T) {
	var log bytes.Buffer
	d := &Daemon{opts: Options{Log: &log, Now: time.Now}}
	rec := httptest.NewRecorder()
	d.answer(rec, httptest.NewRequest("GET", "/x", nil), func(w http.ResponseWriter, _ *http.Request) error {
		w.WriteHeader(http.StatusOK)
		return errors.New("write tcp: broken pipe")
	})
	if rec.Code != 200 || rec.Body.Len() != 0 || log.Len() != 0 {
		t.Errorf("%d %q log %q", rec.Code, rec.Body, log.String())
	}
}

// The mux redirects an unclean path; an authenticated caller sees the
// redirect as before (ADR 0030 point 4).
func TestAPI_AuthenticatedUncleanPathIsRedirected(t *testing.T) {
	d, _ := boot(t, home.Dir(t.TempDir()), nil)
	if r := raw(t, d, "GET", "/api/v1//status", ""); r.status < 300 || r.status > 399 {
		t.Errorf("status %d", r.status)
	}
}

// A value that cannot be encoded is a logged 500 before any header is sent,
// not an empty 200.
func TestAnswer_AnUnencodableAnswerIsALoggedInternalError(t *testing.T) {
	var log bytes.Buffer
	d := &Daemon{opts: Options{Log: &log, Now: time.Now}}
	rec := httptest.NewRecorder()
	d.answer(rec, httptest.NewRequest("GET", "/api/v1/metrics", nil), func(w http.ResponseWriter, _ *http.Request) error {
		return writeJSON(w, http.StatusOK, map[string]float64{"x": math.NaN()})
	})
	if rec.Code != 500 || !strings.Contains(rec.Body.String(), `"code":"internal"`) || !strings.Contains(log.String(), "unsupported value") {
		t.Errorf("%d %s log %q", rec.Code, rec.Body, log.String())
	}
}

// An oversized body closes the connection, as net/http does when it sees the
// limit itself (the writer a handler gets from answer must not hide that). It
// covers a JSON body and a log chunk, which have their own limits.
func TestAPI_OversizedBodyClosesTheConnection(t *testing.T) {
	d, c := boot(t, home.Dir(t.TempDir()), nil)
	run, err := c.CreateRun(context.Background(), api.CreateRunRequest{Pipeline: "x", Steps: []api.PlanStep{{ID: "a"}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, path, body string }{
		{"json", "/runs", `{"pipeline":"x","steps":[],"pad":"` + strings.Repeat("a", maxJSONBody) + `"}`},
		{"log chunk", "/runs/" + run.ID + "/log?offset=0", strings.Repeat("a", api.MaxLogChunk+1)},
	} {
		req, _ := http.NewRequest("POST", "http://"+d.Endpoint().Address+api.Prefix+tc.path, strings.NewReader(tc.body))
		req.Header.Set("Authorization", "Bearer "+d.Endpoint().Token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			if runtime.GOOS != "linux" { // Windows and macOS may reset the connection while the body is sent
				t.Skipf("%s: the server closed the connection before the body was sent: %v", tc.name, err)
			}
			t.Fatalf("%s: %v", tc.name, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != 413 || !resp.Close {
			t.Errorf("%s: status %d, close %v", tc.name, resp.StatusCode, resp.Close)
		}
	}
}
