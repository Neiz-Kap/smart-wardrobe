package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"github.com/Neiz-Kap/smart-laundry/internal/store"
)

type testEnv struct {
	t      *testing.T
	srv    *httptest.Server
	api    *Server
	dbPath string
	now    time.Time
}

func newEnv(t *testing.T) *testEnv {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "sl.db")
	st, err := store.Open(context.Background(), dbPath)
	if err != nil {
		t.Fatal(err)
	}
	env := &testEnv{t: t, dbPath: dbPath, now: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)}
	env.api = &Server{
		Store:         st,
		SessionSecret: []byte("test-secret"),
		UploadDir:     filepath.Join(dir, "uploads"),
		Now:           func() time.Time { return env.now },
	}
	env.srv = httptest.NewServer(env.api.Handler())
	t.Cleanup(func() {
		env.srv.Close()
		_ = env.api.Store.Close()
	})
	return env
}

// reopen closes the database and starts a fresh server on the same file,
// simulating a restart.
func (e *testEnv) reopen() {
	e.t.Helper()
	e.srv.Close()
	_ = e.api.Store.Close()
	st, err := store.Open(context.Background(), e.dbPath)
	if err != nil {
		e.t.Fatal(err)
	}
	e.api.Store = st
	e.srv = httptest.NewServer(e.api.Handler())
}

type client struct {
	env  *testEnv
	http *http.Client
}

func (e *testEnv) client() *client {
	jar, err := cookiejar.New(nil)
	if err != nil {
		e.t.Fatal(err)
	}
	return &client{env: e, http: &http.Client{Jar: jar}}
}

type response struct {
	status int
	header http.Header
	body   []byte
}

func (r response) decode(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal(r.body, v); err != nil {
		t.Fatalf("decode %s: %v", r.body, err)
	}
}

func (r response) errMsg(t *testing.T) string {
	t.Helper()
	var e struct {
		Error string `json:"error"`
	}
	r.decode(t, &e)
	return e.Error
}

func (c *client) raw(method, path, contentType string, body io.Reader) response {
	c.env.t.Helper()
	req, err := http.NewRequest(method, c.env.srv.URL+path, body)
	if err != nil {
		c.env.t.Fatal(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.env.t.Fatal(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		c.env.t.Fatal(err)
	}
	return response{status: res.StatusCode, header: res.Header, body: b}
}

func (c *client) do(method, path string, body any) response {
	c.env.t.Helper()
	var rd io.Reader
	ct := ""
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			c.env.t.Fatal(err)
		}
		rd, ct = bytes.NewReader(b), "application/json"
	}
	return c.raw(method, path, ct, rd)
}

// expect performs a request, asserts the status and decodes the body into out.
func (c *client) expect(status int, method, path string, body, out any) response {
	c.env.t.Helper()
	res := c.do(method, path, body)
	if res.status != status {
		c.env.t.Fatalf("%s %s: status %d, want %d: %s", method, path, res.status, status, res.body)
	}
	if out != nil {
		res.decode(c.env.t, out)
	}
	return res
}

// signup creates a household and returns a logged-in client and the me payload.
func (e *testEnv) signup(name string) (*client, meDTO) {
	e.t.Helper()
	c := e.client()
	var me meDTO
	c.expect(http.StatusCreated, http.MethodPost, "/api/households", map[string]string{"display_name": name}, &me)
	return c, me
}

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}
