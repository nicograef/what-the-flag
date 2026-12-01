//go:build integration

// Package contract tests the API on the real handler chain and database.
package contract

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nicograef/what-the-flag/internal/app"
	"github.com/nicograef/what-the-flag/internal/postgres"
)

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(app.New(app.Deps{
		Pool: postgres.TestPool(t),
		Log:  slog.New(slog.NewTextHandler(t.Output(), nil)),
	}))
	t.Cleanup(srv.Close)
	return srv
}

// client is one browser behind the edge: its own /64 in 2001:db8::/32, sent as X-Forwarded-For, and its own
// cookie jar. The jar treats the loopback server as a secure origin, so the Secure player cookie round-trips.
type client struct {
	t    *testing.T
	http *http.Client
	base string
	ip   string
}

func newClient(t *testing.T, srv *httptest.Server) *client {
	t.Helper()
	ip := make(net.IP, net.IPv6len)
	copy(ip, net.ParseIP("2001:db8::"))
	_, _ = rand.Read(ip[4:8])
	ip[15] = 1
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookie jar: %v", err)
	}
	return &client{t: t, http: &http.Client{Transport: srv.Client().Transport, Jar: jar}, base: srv.URL, ip: ip.String()}
}

// newRequest builds a request from this client. Unsafe methods carry Origin, Content-Type and a JSON
// body ({} when body is nil), as the frontend's client does.
func (c *client) newRequest(method, path string, body any) *http.Request {
	c.t.Helper()
	var reader io.Reader
	unsafe := method != http.MethodGet && method != http.MethodHead
	if unsafe {
		if body == nil {
			body = struct{}{}
		}
		b, err := json.Marshal(body)
		if err != nil {
			c.t.Fatalf("marshal body: %v", err)
		}
		reader = strings.NewReader(string(b))
	}
	req, err := http.NewRequestWithContext(c.t.Context(), method, c.base+path, reader)
	if err != nil {
		c.t.Fatalf("new request: %v", err)
	}
	req.Header.Set("X-Forwarded-For", c.ip)
	if unsafe {
		req.Header.Set("Origin", c.base)
		req.Header.Set("Content-Type", "application/json")
	}
	return req
}

func (c *client) send(req *http.Request) *http.Response {
	c.t.Helper()
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", req.Method, req.URL.RequestURI(), err)
	}
	return resp
}

func (c *client) do(method, path string, body any) *http.Response {
	c.t.Helper()
	return c.send(c.newRequest(method, path, body))
}

func (c *client) get(path string) *http.Response { return c.do(http.MethodGet, path, nil) }

func (c *client) getPage(path, lang, host string) *http.Response {
	c.t.Helper()
	req := c.newRequest(http.MethodGet, path, nil)
	req.Header.Set("Accept-Language", lang)
	if host != "" {
		req.Host = host
	}
	return c.send(req)
}

func (c *client) post(path string, body any) *http.Response {
	return c.do(http.MethodPost, path, body)
}

// decode checks the status and decodes the body strictly, which pins the wire shape.
func decode[T any](t *testing.T, resp *http.Response, status int) T {
	t.Helper()
	return decodeBody[T](t, readBody(t, resp), resp.StatusCode, status)
}

func readBody(t *testing.T, resp *http.Response) []byte {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return body
}

func decodeBody[T any](t *testing.T, body []byte, gotStatus, status int) T {
	t.Helper()
	if gotStatus != status {
		t.Fatalf("status = %d, want %d; body %s", gotStatus, status, body)
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var v T
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		t.Fatalf("trailing data in %s", body)
	}
	return v
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

func expectError(t *testing.T, resp *http.Response, status int, code string) apiError {
	t.Helper()
	env := decode[struct {
		Error apiError `json:"error"`
	}](t, resp, status)
	if env.Error.Code != code || env.Error.Message == "" {
		t.Fatalf("error = %+v, want code %q and a message", env.Error, code)
	}
	return env.Error
}

func expectNoCookies(t *testing.T, resp *http.Response, what string) {
	t.Helper()
	if cookies := resp.Header.Values("Set-Cookie"); len(cookies) != 0 {
		t.Fatalf("%s sets cookies %v", what, cookies)
	}
}
