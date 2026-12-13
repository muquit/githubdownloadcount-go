package main

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

// The page is one self-contained HTML file: the data is embedded as JSON
// and the charts are drawn as inline SVG by a small script in the page, so
// viewing it needs no server and no internet access.
//
//go:embed plot_template.html
var plotTemplate string

const (
	// runs closer together than this are merged, rates over short gaps are noise
	minIntervalGap = 3 * time.Hour
	maxIntervals   = 60
)

type plotAsset struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type plotRelease struct {
	Tag       string      `json:"tag"`
	Published string      `json:"published"`
	Days      float64     `json:"days"`
	Assets    []plotAsset `json:"assets"`
}

type plotInterval struct {
	Label string   `json:"label"`
	When  string   `json:"when"`
	Hours float64  `json:"hours"`
	Delta int      `json:"delta"`
	Rate  float64  `json:"rate"`
	Top   []string `json:"top"`
}

type plotData struct {
	Repo      string         `json:"repo"`
	Generated string         `json:"generated"`
	Releases  []plotRelease  `json:"releases"`
	Intervals []plotInterval `json:"intervals"`
	Serve     bool           `json:"serve"` // served by -serve: show the form on the page
}

// dataDir is where snapshots, history and plots live by default
func dataDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".githubdownloadcount"), nil
}

// defaultSnapshotPath is ~/.githubdownloadcount/user-project.json
func defaultSnapshotPath(user, project string) (string, error) {
	dir, err := dataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, user+"-"+project+".json"), nil
}

// loadIntervals reads the history file that -snapshot appends to and
// returns the rate between consecutive checks.
func loadIntervals(path string) []plotInterval {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	var pts []Snapshot
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var s Snapshot
		if json.Unmarshal([]byte(line), &s) != nil {
			continue
		}
		if s.Version != snapshotVersion {
			continue // older format, keys were not unique per release
		}
		pts = append(pts, s)
	}
	sort.SliceStable(pts, func(i, j int) bool { return pts[i].Taken.Before(pts[j].Taken) })

	var kept []Snapshot
	for _, p := range pts {
		if len(kept) == 0 || p.Taken.Sub(kept[len(kept)-1].Taken) >= minIntervalGap {
			kept = append(kept, p)
		}
	}

	var out []plotInterval
	for i := 1; i < len(kept); i++ {
		a, b := kept[i-1], kept[i]
		hours := b.Taken.Sub(a.Taken).Hours()
		type kv struct {
			k string
			v int
		}
		var deltas []kv
		total := 0
		for k, v := range b.Counts {
			if d := v - a.Counts[k]; d != 0 {
				deltas = append(deltas, kv{k, d})
				total += d
			}
		}
		sort.Slice(deltas, func(x, y int) bool {
			if deltas[x].v != deltas[y].v {
				return deltas[x].v > deltas[y].v
			}
			return deltas[x].k < deltas[y].k
		})
		top := []string{}
		for _, d := range deltas {
			if len(top) == 3 {
				break
			}
			top = append(top, fmt.Sprintf("%+d %s", d.v, d.k))
		}
		lt := b.Taken.Local()
		out = append(out, plotInterval{
			Label: lt.Format("01-02"),
			When:  lt.Format("2006-01-02 15:04"),
			Hours: float64(int(hours*10+0.5)) / 10,
			Delta: total,
			Rate:  float64(total) / (hours / 24),
			Top:   top,
		})
	}
	if len(out) > maxIntervals {
		out = out[len(out)-maxIntervals:]
	}
	return out
}

// buildPlotHTML fills the page template with the data
func buildPlotHTML(user, project string, releases []Release, intervals []plotInterval, now time.Time, serve bool) (string, error) {
	d := plotData{
		Repo:      user + "/" + project,
		Generated: now.UTC().Format("2006-01-02 15:04 UTC"),
		Intervals: intervals,
		Serve:     serve,
	}
	if d.Intervals == nil {
		d.Intervals = []plotInterval{}
	}
	for _, r := range releases {
		days := now.Sub(r.PublishedAt).Hours() / 24
		if days < 0.01 {
			days = 0.01
		}
		pr := plotRelease{Tag: r.TagName, Published: r.PublishedAt.Format("2006-01-02"), Days: days,
			Assets: []plotAsset{}}
		for _, a := range r.Assets {
			pr.Assets = append(pr.Assets, plotAsset{Name: a.Name, Count: a.DownloadCount})
		}
		d.Releases = append(d.Releases, pr)
	}
	// encoding/json escapes <, > and & so the data cannot end the script element
	b, err := json.Marshal(d)
	if err != nil {
		return "", err
	}
	page := strings.Replace(plotTemplate, "__DATA__", string(b), 1)
	return strings.Replace(page, "<!--__CSP__-->", "", 1), nil
}

// writePlot writes the page to out and, unless noOpen, opens it in the
// default browser. historyPath is the snapshot's history file.
func writePlot(user, project string, releases []Release, historyPath, out string, noOpen bool) error {
	html, err := buildPlotHTML(user, project, releases, loadIntervals(historyPath), time.Now(), false)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(out, []byte(html), 0644); err != nil {
		return err
	}
	fmt.Printf("\nwrote %s\n", out)
	if !noOpen {
		if err := openInBrowser(out); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: cannot open the browser: %v (open the file by hand)\n", err)
		}
	}
	return nil
}

// openInBrowser opens a file with the system's default handler
func openInBrowser(path string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

var gitRemoteRe = regexp.MustCompile(`github\.com[:/]+([^/]+)/([^/]+?)(?:\.git)?/?$`)

// repoFromGit returns user and project from the "origin" remote of the
// current directory, or empty strings.
func repoFromGit() (string, string) {
	out, err := exec.Command("git", "remote", "get-url", "origin").Output()
	if err != nil {
		return "", ""
	}
	m := gitRemoteRe.FindStringSubmatch(strings.TrimSpace(string(out)))
	if m == nil {
		return "", ""
	}
	return m[1], m[2]
}
