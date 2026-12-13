package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed serve_form.html
var serveFormHTML string

var serveForm = template.Must(template.New("form").Parse(serveFormHTML))

const (
	defaultPort   = 9495
	cacheTTL      = 10 * time.Minute // GitHub API requests are limited, so reuse results
	maxCacheItems = 500
	maxFetches    = 4 // concurrent requests to GitHub
)

var nameRe = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}$`)

// validName accepts what GitHub allows in user and project names. The
// names end up in an API URL and a file name, so nothing else gets through.
func validName(s string) bool {
	return nameRe.MatchString(s) && strings.Trim(s, ".") != ""
}

type cacheEntry struct {
	releases []Release
	at       time.Time
}

type server struct {
	fetch func(user, project string) ([]Release, error)
	now   func() time.Time
	sem   chan struct{}
	mu    sync.Mutex
	cache map[string]cacheEntry
}

func newServer(fetch func(user, project string) ([]Release, error)) *server {
	return &server{
		fetch: fetch,
		now:   time.Now,
		sem:   make(chan struct{}, maxFetches),
		cache: map[string]cacheEntry{},
	}
}

// releases returns the releases of a project, from the cache if recent
func (s *server) releases(user, project string) ([]Release, error) {
	key := strings.ToLower(user + "/" + project)
	s.mu.Lock()
	e, ok := s.cache[key]
	s.mu.Unlock()
	if ok && s.now().Sub(e.at) < cacheTTL {
		return e.releases, nil
	}

	s.sem <- struct{}{}
	defer func() { <-s.sem }()
	rels, err := s.fetch(user, project)
	if err != nil {
		return nil, err
	}
	if len(rels) == 0 {
		return nil, &apiError{Status: http.StatusNotFound, Msg: "No releases found for this project"}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.cache) >= maxCacheItems {
		var oldest string
		var oldestAt time.Time
		for k, v := range s.cache {
			if oldest == "" || v.at.Before(oldestAt) {
				oldest, oldestAt = k, v.at
			}
		}
		delete(s.cache, oldest)
	}
	s.cache[key] = cacheEntry{rels, s.now()}
	return rels, nil
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleForm)
	mux.HandleFunc("/plot", s.handlePlot)
	return secure(mux)
}

// secure allows only GET and HEAD and adds headers that stop the browser
// from doing anything but running the page's own script and styles.
func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; "+
			"style-src 'unsafe-inline'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

type formData struct {
	User, Project, Error string
}

func renderForm(w http.ResponseWriter, status int, d formData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	serveForm.Execute(w, d)
}

func (s *server) handleForm(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	renderForm(w, http.StatusOK, formData{})
}

func (s *server) handlePlot(w http.ResponseWriter, r *http.Request) {
	user := strings.TrimSpace(r.URL.Query().Get("user"))
	project := strings.TrimSpace(r.URL.Query().Get("project"))
	if user == "" && project == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if !validName(user) || !validName(project) {
		// the form template escapes the echoed values
		renderForm(w, http.StatusBadRequest, formData{User: user, Project: project,
			Error: "Enter a GitHub user and a project name (letters, digits, '.', '_' and '-')."})
		return
	}

	rels, err := s.releases(user, project)
	if err != nil {
		status := http.StatusBadGateway
		var ae *apiError
		if errors.As(err, &ae) {
			switch ae.Status {
			case http.StatusNotFound:
				status = http.StatusNotFound
			case http.StatusForbidden, http.StatusTooManyRequests:
				status = http.StatusTooManyRequests
			}
		}
		renderForm(w, status, formData{User: user, Project: project, Error: err.Error()})
		return
	}

	// no history chart when served: the server does not record checks
	page, err := buildPlotHTML(user, project, rels, nil, s.now(), true)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, page)
}

// runServe serves the form and the plot pages until interrupted
func runServe(listen string, port int, noOpen bool) int {
	if port < 1 || port > 65535 {
		fmt.Fprintf(os.Stderr, "Error: invalid port %d\n", port)
		return 1
	}
	ln, err := net.Listen("tcp", net.JoinHostPort(listen, strconv.Itoa(port)))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	srv := &http.Server{
		Handler:           newServer(fetchReleases).routes(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}

	ip := net.ParseIP(listen)
	loopback := listen == "localhost" || (ip != nil && ip.IsLoopback())
	url := "http://localhost:" + strconv.Itoa(port) + "/"
	fmt.Printf("Serving on %s (listening on %s, Ctrl-C to stop)\n", url, ln.Addr())
	if !loopback {
		fmt.Println("Note: the server is reachable from other machines. Anyone who can reach it can use it")
		fmt.Println("and spends your GitHub API quota (60 requests an hour without GITHUB_TOKEN).")
		fmt.Println("Use -listen 127.0.0.1 to allow only this machine.")
	}
	if !noOpen {
		if err := openInBrowser(url); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: cannot open the browser: %v (open %s by hand)\n", err, url)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()
	select {
	case err := <-errCh:
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(shutdownCtx)
	fmt.Println("\nStopped")
	return 0
}
