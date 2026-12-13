package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const defaultStaticOut = "index.html"

// staticCSP lets the page talk to nothing but the GitHub API. It is a meta
// tag because a static host may not let you set response headers.
const staticCSP = `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; ` +
	`script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src https://api.github.com; ` +
	`form-action 'self'; base-uri 'none'">`

// buildStaticHTML returns a page that fetches the releases itself, in the
// visitor's browser, so it can be hosted anywhere. user and project are
// optional: when both are given, the page shows them if the URL has no
// ?user=...&project=... of its own.
func buildStaticHTML(user, project string) (string, error) {
	repo := ""
	if user != "" && project != "" {
		repo = user + "/" + project
	}
	b, err := json.Marshal(map[string]any{"static": true, "repo": repo})
	if err != nil {
		return "", err
	}
	page := strings.Replace(plotTemplate, "__DATA__", string(b), 1)
	return strings.Replace(page, "<!--__CSP__-->", staticCSP, 1), nil
}

// writeStatic writes the static page to out
func writeStatic(user, project, out string, noOpen bool) error {
	if (user == "") != (project == "") {
		return fmt.Errorf("give both -user and -project, or neither")
	}
	if user != "" && (!validName(user) || !validName(project)) {
		return fmt.Errorf("invalid user or project name")
	}
	if out == "" {
		out = defaultStaticOut
	}
	page, err := buildStaticHTML(user, project)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(out, []byte(page), 0644); err != nil {
		return err
	}
	fmt.Printf("wrote %s\n", out)
	if !noOpen {
		if err := openInBrowser(out); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: cannot open the browser: %v (open the file by hand)\n", err)
		}
	}
	return nil
}
