package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBuildStaticHTML(t *testing.T) {
	page, err := buildStaticHTML("muquit", "proj")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"static":true`, `"repo":"muquit/proj"`, "connect-src https://api.github.com"} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Contains(page, "const BOOT = __DATA__") || strings.Contains(page, "<!--__CSP__-->") {
		t.Error("placeholder left in the page")
	}
}

func TestPlotPageHasNoCSPMeta(t *testing.T) {
	page, err := buildPlotHTML("u", "p", nil, nil, time.Now(), false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(page, "Content-Security-Policy") || strings.Contains(page, "__CSP__") {
		t.Error("-plot page should not carry the static CSP or the placeholder")
	}
}

func TestWriteStaticValidation(t *testing.T) {
	out := filepath.Join(t.TempDir(), "x.html")
	if err := writeStatic("onlyuser", "", out, true); err == nil {
		t.Error("expected an error when only one of user/project is given")
	}
	if err := writeStatic("a/b", "p", out, true); err == nil {
		t.Error("expected an error for an invalid name")
	}
	if err := writeStatic("", "", out, true); err != nil {
		t.Errorf("no user/project should be fine: %v", err)
	}
}
