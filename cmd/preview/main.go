// Command preview builds the docs site, serves it on localhost, rebuilds it
// when source files change, and reloads open browser tabs after each
// successful build. Run it from the repository root.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Printf("preview: %v", err)
		os.Exit(1)
	}
}

func run() error {
	port := flag.Int("port", 3000, "port to serve the site on")
	dir := flag.String("dir", "build", "directory to serve")
	watchUI := flag.Bool("watch-ui", false, "also watch ui/src and rebuild the UI bundle when it changes")
	interval := flag.Duration("interval", 500*time.Millisecond, "how often to check source files for changes")
	flag.Parse()

	log.SetFlags(log.Ltime)
	log.SetPrefix("[preview] ")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	addr := fmt.Sprintf(":%d", *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("cannot listen on port %d: %w\n"+
			"Another process is using the port. Stop it, or pass -port to choose a different one", *port, err)
	}

	reloads := newHub()
	srv := &http.Server{
		Handler:           newHandler(*dir, reloads),
		ReadHeaderTimeout: 10 * time.Second,
		// Open event streams use the request context, so cancelling this
		// context on Ctrl+C lets them return and the server shut down.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()
	url := fmt.Sprintf("http://localhost:%d", *port)
	log.Printf("serving %s at %s after the first build", *dir, url)

	q := newQueue()
	builds := make(chan struct{})
	go func() {
		defer close(builds)
		q.run(ctx, func(ctx context.Context, ui bool) error {
			return build(ctx, ui)
		}, func() {
			reloads.broadcast()
			log.Printf("ready at %s (open tabs reload)", url)
		})
	}()

	// The first build.
	q.request(*watchUI)

	sources := []watchSet{{ui: false, roots: []string{"docs", "antora-playbook.yml"}}}
	if *watchUI {
		sources = append(sources, watchSet{ui: true, roots: []string{filepath.Join("ui", "src")}})
	}
	go watch(ctx, *interval, sources, q.request)

	select {
	case <-ctx.Done():
	case err := <-serveErr:
		return fmt.Errorf("server stopped: %w", err)
	}

	log.Print("stopping")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Printf("shutdown: %v", err)
	}
	<-builds
	return nil
}
