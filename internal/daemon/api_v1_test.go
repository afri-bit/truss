package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/afri-bit/truss/internal/api"
	"github.com/afri-bit/truss/internal/home"
	"github.com/afri-bit/truss/internal/registry"
	"github.com/afri-bit/truss/internal/runs"
)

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
		if token == "" {
			token = d.Endpoint().Token
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if host != "" {
		req.Host = host
	}
	resp, err := http.DefaultClient.Do(req)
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
	tooBig := `{"pipeline":"x","steps":[],"pad":"` + strings.Repeat("a", maxJSONBody) + `"}`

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
		{"too large", "POST", "/runs", tooBig, 413, api.CodeTooLarge},
		{"missing directory", "GET", "/fs?path=" + filepath.Join(t.TempDir(), "gone"), "", 404, api.CodeNotFound},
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
			for name, token := range map[string]string{"none": "-", "wrong": "wrong", "empty": ""} {
				if name == "empty" { // "Bearer " with nothing after it
					req, _ := http.NewRequest(m, "http://"+d.Endpoint().Address+path, strings.NewReader(string(reg)))
					req.Header.Set("Authorization", "Bearer ")
					resp, err := http.DefaultClient.Do(req)
					if err != nil {
						t.Fatal(err)
					}
					_ = resp.Body.Close()
					if resp.StatusCode != http.StatusUnauthorized {
						t.Errorf("%s %s with an empty token: %d", m, path, resp.StatusCode)
					}
					continue
				}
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
	// Anything under /api/ is behind the token, a version that does not exist
	// and a path the mux would redirect included.
	for _, p := range []string{"/api/v2/x", "/api/", "/api/v1//status", "/api/v1/flows/x/../status"} {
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
