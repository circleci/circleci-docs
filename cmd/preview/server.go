package main

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const eventsPath = "/__preview/events"

// sitePath is the path the site is published under. The server serves the
// build at both / and sitePath, so relative links and absolute links that
// start with sitePath both work.
const sitePath = "/docs"

// reloadScript is added to every HTML page. It reloads the tab when the
// server reports a finished build.
const reloadScript = `<script>(function(){var s=new EventSource("` + eventsPath +
	`");s.onmessage=function(){location.reload()}})()</script>`

// newHandler serves the files in root, at / and at sitePath. It adds the
// reload script to HTML pages, serves root/404.html for missing files, and
// turns off caching.
func newHandler(root string, reloads *hub) http.Handler {
	files := http.FileServer(http.Dir(root))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == eventsPath {
			reloads.serve(w, r)
			return
		}
		if r.URL.Path == sitePath {
			http.Redirect(w, r, sitePath+"/", http.StatusMovedPermanently)
			return
		}

		w.Header().Set("Cache-Control", "no-store")

		// Always fetch the full file, so the reload script can be added and
		// the length of a HEAD response matches GET.
		head := r.Method == http.MethodHead
		fr := r.Clone(r.Context())
		fr.Header.Del("If-Modified-Since")
		fr.Header.Del("If-None-Match")
		if head {
			fr.Method = http.MethodGet
		}
		if rest, ok := strings.CutPrefix(fr.URL.Path, sitePath+"/"); ok {
			fr.URL.Path = "/" + rest
			fr.URL.RawPath = ""
		}

		iw := &interceptWriter{w: w, head: head}
		files.ServeHTTP(iw, fr)

		switch iw.mode {
		case modeNotFound:
			serveNotFound(w, r, root)
		case modeHTML:
			body := injectScript(iw.buf.Bytes())
			w.Header().Set("Content-Length", strconv.Itoa(len(body)))
			w.WriteHeader(http.StatusOK)
			if r.Method != http.MethodHead {
				_, _ = w.Write(body)
			}
		case modePassThrough:
		}
	})
}

func serveNotFound(w http.ResponseWriter, r *http.Request, root string) {
	h := w.Header()
	h.Del("Content-Length")
	h.Del("X-Content-Type-Options")

	page, err := os.ReadFile(filepath.Join(root, "404.html"))
	if err != nil {
		h.Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_, _ = fmt.Fprintln(w, "404 page not found")
		return
	}

	body := injectScript(page)
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusNotFound)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}

// injectScript adds the reload script before the closing body tag, or at
// the end of the page if there is none.
func injectScript(page []byte) []byte {
	i := bytes.LastIndex(bytes.ToLower(page), []byte("</body>"))
	if i < 0 {
		return append(append([]byte{}, page...), reloadScript...)
	}
	out := make([]byte, 0, len(page)+len(reloadScript))
	out = append(out, page[:i]...)
	out = append(out, reloadScript...)
	return append(out, page[i:]...)
}

type writeMode int

const (
	modePassThrough writeMode = iota
	modeHTML                  // a successful HTML response, held back so the script can be added
	modeNotFound              // a 404, replaced with the site's 404 page
)

// interceptWriter sits between http.FileServer and the client. It passes
// most responses straight through, and holds back HTML pages and 404s so
// the handler can change them.
type interceptWriter struct {
	w       http.ResponseWriter
	head    bool // the client asked for headers only
	mode    writeMode
	started bool
	buf     bytes.Buffer
}

func (iw *interceptWriter) Header() http.Header { return iw.w.Header() }

func (iw *interceptWriter) WriteHeader(code int) {
	if iw.started {
		return
	}
	iw.started = true
	switch {
	case code == http.StatusNotFound:
		iw.mode = modeNotFound
	case code == http.StatusOK && strings.HasPrefix(iw.w.Header().Get("Content-Type"), "text/html"):
		iw.mode = modeHTML
		iw.w.Header().Del("Content-Length")
	default:
		iw.w.WriteHeader(code)
	}
}

func (iw *interceptWriter) Write(p []byte) (int, error) {
	if !iw.started {
		iw.WriteHeader(http.StatusOK)
	}
	switch iw.mode {
	case modeNotFound:
		return len(p), nil
	case modeHTML:
		return iw.buf.Write(p)
	case modePassThrough:
	}
	if iw.head {
		return len(p), nil
	}
	return iw.w.Write(p)
}

// hub keeps track of open tabs and tells them to reload.
type hub struct {
	mu        sync.Mutex
	clients   map[chan struct{}]struct{}
	keepAlive time.Duration
}

func newHub() *hub {
	return &hub{clients: map[chan struct{}]struct{}{}, keepAlive: 25 * time.Second}
}

// broadcast tells every open tab to reload.
func (h *hub) broadcast() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.clients {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

func (h *hub) add() chan struct{} {
	ch := make(chan struct{}, 1)
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

func (h *hub) remove(ch chan struct{}) {
	h.mu.Lock()
	delete(h.clients, ch)
	h.mu.Unlock()
}

// serve holds open an event stream for one tab until the tab closes or the
// server stops.
func (h *hub) serve(w http.ResponseWriter, r *http.Request) {
	ch := h.add()
	defer h.remove(ch)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	rc := http.NewResponseController(w)

	send := func(msg string) bool {
		if _, err := fmt.Fprint(w, msg); err != nil {
			return false
		}
		return rc.Flush() == nil
	}

	if !send(": connected\n\n") {
		return
	}

	ticker := time.NewTicker(h.keepAlive)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			if !send(": keep-alive\n\n") {
				return
			}
		case <-ch:
			if !send("data: reload\n\n") {
				return
			}
		}
	}
}
