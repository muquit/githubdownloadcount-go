package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testServer(calls *int, rels []Release, err error) http.Handler {
	s := newServer(func(user, project string) ([]Release, error) {
		*calls++
		return rels, err
	})
	return s.routes()
}

func get(h http.Handler, method, target string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, target, nil))
	return w
}

var oneRelease = []Release{{TagName: "v1", PublishedAt: time.Now().Add(-48 * time.Hour),
	Assets: []Asset{{Name: "a.zip", DownloadCount: 7}}}}

func TestServeForm(t *testing.T) {
	var calls int
	w := get(testServer(&calls, nil, nil), "GET", "/")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Submit") {
		t.Errorf("form: code %d body %q", w.Code, w.Body.String())
	}
	if w := get(testServer(&calls, nil, nil), "GET", "/nope"); w.Code != 404 {
		t.Errorf("unknown path: code %d", w.Code)
	}
}

func TestServePlot(t *testing.T) {
	var calls int
	h := testServer(&calls, oneRelease, nil)
	w := get(h, "GET", "/plot?user=u&project=p")
	if w.Code != 200 {
		t.Fatalf("code %d", w.Code)
	}
	b := w.Body.String()
	if !strings.Contains(b, `"repo":"u/p"`) || !strings.Contains(b, `"serve":true`) {
		t.Error("page does not contain the data")
	}
	if !strings.Contains(b, `"intervals":[]`) {
		t.Error("served page should have no history intervals")
	}
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "default-src 'none'") {
		t.Error("no content security policy")
	}
	// second request is served from the cache
	get(h, "GET", "/plot?user=U&project=P")
	if calls != 1 {
		t.Errorf("GitHub was asked %d times, want 1", calls)
	}
}

func TestServeBadInput(t *testing.T) {
	var calls int
	h := testServer(&calls, oneRelease, nil)
	for _, q := range []string{"user=<script>alert(1)</script>&project=p", "user=u&project=..", "user=u&project=a/b", "user=u"} {
		w := get(h, "GET", "/plot?"+q)
		if w.Code != 400 {
			t.Errorf("%q: code %d, want 400", q, w.Code)
		}
		if strings.Contains(w.Body.String(), "<script>alert") {
			t.Errorf("%q: input echoed unescaped", q)
		}
	}
	if calls != 0 {
		t.Errorf("GitHub was asked %d times for invalid input", calls)
	}
	if w := get(h, "GET", "/plot"); w.Code != http.StatusSeeOther {
		t.Errorf("no input: code %d, want redirect", w.Code)
	}
}

func TestServeErrors(t *testing.T) {
	var calls int
	w := get(testServer(&calls, nil, &apiError{Status: 404, Msg: "u/p not found on GitHub."}), "GET", "/plot?user=u&project=p")
	if w.Code != 404 || !strings.Contains(w.Body.String(), "not found on GitHub") {
		t.Errorf("not found: code %d", w.Code)
	}
	w = get(testServer(&calls, nil, &apiError{Status: 403, Msg: "rate limited"}), "GET", "/plot?user=u&project=p")
	if w.Code != 429 {
		t.Errorf("rate limit: code %d, want 429", w.Code)
	}
	w = get(testServer(&calls, nil, errors.New("dial tcp: timeout")), "GET", "/plot?user=u&project=p")
	if w.Code != 502 {
		t.Errorf("network error: code %d, want 502", w.Code)
	}
	w = get(testServer(&calls, []Release{}, nil), "GET", "/plot?user=u&project=p")
	if w.Code != 404 || !strings.Contains(w.Body.String(), "No releases found") {
		t.Errorf("no releases: code %d", w.Code)
	}
}

func TestServeMethods(t *testing.T) {
	var calls int
	h := testServer(&calls, oneRelease, nil)
	if w := get(h, "POST", "/plot?user=u&project=p"); w.Code != 405 {
		t.Errorf("POST: code %d, want 405", w.Code)
	}
	if w := get(h, "HEAD", "/"); w.Code != 200 {
		t.Errorf("HEAD: code %d", w.Code)
	}
}

func TestValidName(t *testing.T) {
	for s, want := range map[string]bool{"muquit": true, "mailsend-go": true, "a.b_c": true, "": false, ".": false, "..": false,
		"a/b": false, "a b": false, "a;b": false, strings.Repeat("x", 101): false} {
		if got := validName(s); got != want {
			t.Errorf("validName(%q) = %v, want %v", s, got, want)
		}
	}
}
