package main

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"
)

func writeSite(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		err := os.MkdirAll(filepath.Dir(path), 0o755)
		assert.NilError(t, err)
		err = os.WriteFile(path, []byte(body), 0o644)
		assert.NilError(t, err)
	}
	return root
}

func testSite(t *testing.T) string {
	t.Helper()
	return writeSite(t, map[string]string{
		"index.html":                        "<html><body><h1>Home</h1></body></html>",
		"guides/getting-started/index.html": "<html><body><h1>Nested</h1></body></html>",
		"_/css/site.css":                    "body { color: red; }",
		"_/img/logo.svg":                    `<svg xmlns="http://www.w3.org/2000/svg"></svg>`,
		"404.html":                          "<html><BODY><h1>Page not found</h1></BODY></html>",
	})
}

type response struct {
	status int
	header http.Header
	body   string
}

func get(t *testing.T, h http.Handler, method, path string) response {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return response{status: rec.Code, header: rec.Header(), body: rec.Body.String()}
}

func TestHandlerServesFiles(t *testing.T) {
	h := newHandler(testSite(t), newHub())

	tests := []struct {
		name        string
		path        string
		contentType string
		contains    string
		injected    bool
	}{
		{
			name:        "home page",
			path:        "/",
			contentType: "text/html",
			contains:    "<h1>Home</h1>",
			injected:    true,
		},
		{
			name:        "nested page with trailing slash",
			path:        "/guides/getting-started/",
			contentType: "text/html",
			contains:    "<h1>Nested</h1>",
			injected:    true,
		},
		{
			name:        "stylesheet",
			path:        "/_/css/site.css",
			contentType: "text/css",
			contains:    "color: red",
		},
		{
			name:        "image",
			path:        "/_/img/logo.svg",
			contentType: "image/svg+xml",
			contains:    "<svg",
		},
		{
			name:        "page under the site path",
			path:        "/docs/guides/getting-started/",
			contentType: "text/html",
			contains:    "<h1>Nested</h1>",
			injected:    true,
		},
		{
			name:        "stylesheet under the site path",
			path:        "/docs/_/css/site.css",
			contentType: "text/css",
			contains:    "color: red",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := get(t, h, http.MethodGet, tt.path)
			assert.Equal(t, res.status, http.StatusOK)
			assert.Check(t, strings.HasPrefix(res.header.Get("Content-Type"), tt.contentType),
				"Content-Type = %q", res.header.Get("Content-Type"))
			assert.Check(t, cmp.Contains(res.body, tt.contains))
			assert.Check(t, cmp.Equal(strings.Contains(res.body, reloadScript), tt.injected),
				"reload script present")
			assert.Check(t, cmp.Equal(res.header.Get("Cache-Control"), "no-store"))
		})
	}
}

func TestHandlerContentLengthMatchesBody(t *testing.T) {
	h := newHandler(testSite(t), newHub())

	res := get(t, h, http.MethodGet, "/")
	assert.Check(t, cmp.Equal(res.header.Get("Content-Length"), strconv.Itoa(len(res.body))))

	head := get(t, h, http.MethodHead, "/")
	assert.Check(t, cmp.Equal(head.status, http.StatusOK))
	assert.Check(t, cmp.Equal(head.body, ""))
	assert.Check(t, cmp.Equal(head.header.Get("Content-Length"), res.header.Get("Content-Length")))
}

func TestHandlerRedirects(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		location string
	}{
		{
			name:     "page without trailing slash",
			path:     "/guides/getting-started",
			location: "getting-started/",
		},
		{
			name:     "site path without trailing slash",
			path:     "/docs",
			location: "/docs/",
		},
	}
	h := newHandler(testSite(t), newHub())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := get(t, h, http.MethodGet, tt.path)
			assert.Equal(t, res.status, http.StatusMovedPermanently)
			assert.Check(t, cmp.Equal(res.header.Get("Location"), tt.location))
		})
	}
}

func TestHandlerIgnoresConditionalRequests(t *testing.T) {
	h := newHandler(testSite(t), newHub())

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	req.Header.Set("If-Modified-Since", time.Now().Add(time.Hour).UTC().Format(http.TimeFormat))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	assert.Equal(t, rec.Code, http.StatusOK)
	assert.Check(t, cmp.Contains(rec.Body.String(), reloadScript))
}

func TestHandlerNotFound(t *testing.T) {
	t.Run("site 404 page", func(t *testing.T) {
		h := newHandler(testSite(t), newHub())
		res := get(t, h, http.MethodGet, "/no/such/page/")
		assert.Equal(t, res.status, http.StatusNotFound)
		assert.Check(t, cmp.Contains(res.body, "Page not found"))
		assert.Check(t, cmp.Contains(res.body, reloadScript+"</BODY>"))
		assert.Check(t, strings.HasPrefix(res.header.Get("Content-Type"), "text/html"),
			"Content-Type = %q", res.header.Get("Content-Type"))
		assert.Check(t, cmp.Equal(res.header.Get("Content-Length"), strconv.Itoa(len(res.body))))
	})

	t.Run("no 404 page in the build", func(t *testing.T) {
		h := newHandler(writeSite(t, map[string]string{"index.html": "<body></body>"}), newHub())
		res := get(t, h, http.MethodGet, "/missing.css")
		assert.Equal(t, res.status, http.StatusNotFound)
		assert.Check(t, cmp.Contains(res.body, "404 page not found"))
	})

	t.Run("path outside the root", func(t *testing.T) {
		h := newHandler(testSite(t), newHub())
		res := get(t, h, http.MethodGet, "/../../etc/passwd")
		assert.Check(t, res.status != http.StatusOK, "status = %d, want the request refused", res.status)
	})
}

func TestInjectScript(t *testing.T) {
	tests := []struct {
		name string
		page string
		want string
	}{
		{
			name: "before closing body",
			page: "<p>a</p></body></html>",
			want: "<p>a</p>" + reloadScript + "</body></html>",
		},
		{
			name: "uppercase body",
			page: "<p>a</p></BODY>",
			want: "<p>a</p>" + reloadScript + "</BODY>",
		},
		{
			name: "last body tag wins",
			page: "<code></body></code></body>",
			want: "<code></body></code>" + reloadScript + "</body>",
		},
		{
			name: "no body tag",
			page: "<p>a</p>",
			want: "<p>a</p>" + reloadScript,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Check(t, cmp.Equal(string(injectScript([]byte(tt.page))), tt.want))
		})
	}
}

// TestEventsReloadOpenTabs uses a real HTTP server, so it cannot run inside
// synctest.
func TestEventsReloadOpenTabs(t *testing.T) {
	reloads := newHub()
	reloads.keepAlive = 20 * time.Millisecond
	srv := httptest.NewServer(newHandler(testSite(t), reloads))
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancel)

	open := func() *bufio.Reader {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+eventsPath, nil)
		assert.NilError(t, err)
		res, err := srv.Client().Do(req)
		assert.NilError(t, err)
		t.Cleanup(func() { _ = res.Body.Close() })
		assert.Equal(t, res.Header.Get("Content-Type"), "text/event-stream")
		r := bufio.NewReader(res.Body)
		// The hub registers a tab before it sends this line.
		readUntil(t, r, ": connected")
		return r
	}

	tab1, tab2 := open(), open()

	readUntil(t, tab1, ": keep-alive")

	reloads.broadcast()
	readUntil(t, tab1, "data: reload")
	readUntil(t, tab2, "data: reload")
}

func readUntil(t *testing.T, r *bufio.Reader, want string) {
	t.Helper()
	for {
		line, err := r.ReadString('\n')
		if strings.TrimSpace(line) == want {
			return
		}
		assert.NilError(t, err, "stream ended before %q", want)
	}
}
