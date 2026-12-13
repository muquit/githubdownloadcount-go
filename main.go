package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

/////////////////////////////////////////////////////////////////////
// Print githup download counts of pojects with Releases
// Developed with Claude AI 3.7 Sonnet, working under my guidance and
// instructions.
// muquit@muquit.com Mar-21-2025
/////////////////////////////////////////////////////////////////////

// version is set at build time from the VERSION file by the Makefile
// (-ldflags "-X main.version=x.y.z"); "dev" for a plain go build.
var version = "dev"

const (
	githubAPIURL = "https://api.github.com/repos/"
	userAgent    = "githubdownloadcount-go"
	//	smallSpanStart = "<span style=\"font-size: 0.8em; color: gray;\">"
	//	smallSpanEnd   = "</span>"
	smallSpanStart = "<sub>"
	smallSpanEnd   = "</sub>"
	myUrl          = "https://github.com/muquit/githubdownloadcount-go"
)

type Asset struct {
	Name          string `json:"name"`
	DownloadCount int    `json:"download_count"`
}

// apiError is a failed GitHub API request; Status is the HTTP status code
type apiError struct {
	Status int
	Msg    string
}

func (e *apiError) Error() string { return e.Msg }

type Release struct {
	TagName     string    `json:"tag_name"`
	PublishedAt time.Time `json:"published_at"`
	Assets      []Asset   `json:"assets"`
}

// Snapshot is saved with -snapshot so the next run can show the
// change since then (the API only gives cumulative counts)
type Snapshot struct {
	Version int            `json:"version"` // 2: keys are "tag/asset name"
	Taken   time.Time      `json:"taken"`
	Counts  map[string]int `json:"counts"` // "tag/asset name" -> count
}

// snapshotVersion 1 keyed counts by asset name only, which lost downloads
// when the same file name exists in several releases
const snapshotVersion = 2

func main() {
	// Define command line arguments
	var user string
	var project string
	var markdown bool
	var showVersion bool
	var summary bool
	var snapshotFile string
	var plot bool
	var plotOut string
	var noOpen bool
	var serve bool
	var static bool
	var port int
	var listen string

	flag.StringVar(&user, "user", "", "Name of the github user")
	flag.StringVar(&project, "project", "", "Name of the github project")
	flag.BoolVar(&markdown, "markdown", false, "Output as markdown table")
	flag.BoolVar(&showVersion, "version", false, "Show version information")
	flag.BoolVar(&summary, "summary", false, "Show per-release totals with age and downloads/day")
	flag.StringVar(&snapshotFile, "snapshot", "", "Compare with the counts saved in this file, show the change and rate since then, then update the file")

	flag.BoolVar(&plot, "plot", false, "Update the snapshot (default ~/.githubdownloadcount/user-project.json), then write an HTML page with charts and open it in the browser")
	flag.StringVar(&plotOut, "o", "", "With -plot or -static: write the page to this file (default: next to the snapshot, .html)")
	flag.BoolVar(&noOpen, "no-open", false, "With -plot, -static or -serve: do not open the browser")
	flag.BoolVar(&serve, "serve", false, "Run as a web server: a page asks for a user and project and shows the plots")
	flag.BoolVar(&static, "static", false, "Write a static HTML page (default index.html, or -o) that fetches the releases in the browser, so it can be hosted anywhere. -user and -project are optional defaults")
	flag.IntVar(&port, "port", defaultPort, "With -serve: port to listen on")
	flag.StringVar(&listen, "listen", "0.0.0.0", "With -serve: address to listen on (use 127.0.0.1 to allow only this machine)")

	// Custom usage function to mimic Optimist's help format
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "%s v%s\n", os.Args[0], version)
		fmt.Fprintf(os.Stderr, "A program to display github download count for a project\n")
		fmt.Fprintf(os.Stderr, "Usage: %s options\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Where the options are:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	// Show version if requested
	if showVersion {
		fmt.Printf("%s v%s\n", os.Args[0], version)
		os.Exit(0)
	}

	if serve {
		os.Exit(runServe(listen, port, noOpen))
	}

	if static {
		if err := writeStatic(user, project, plotOut, noOpen); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	// Neither given: take them from the origin remote of the current directory
	if user == "" && project == "" {
		user, project = repoFromGit()
	}

	// Check for required arguments
	if user == "" || project == "" {
		fmt.Fprintf(os.Stderr, "Error: Missing required arguments. Both --user and --project are required.\n")
		flag.Usage()
		os.Exit(1)
	}

	if plot && snapshotFile == "" {
		p, err := defaultSnapshotPath(user, project)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v (use -snapshot FILE)\n", err)
			os.Exit(1)
		}
		snapshotFile = p
	}
	if summary || snapshotFile != "" || plot {
		os.Exit(runAnalysis(user, project, summary, snapshotFile, plot, plotOut, noOpen))
	}
	exitCode := showDownloadCounts(user, project, markdown)
	os.Exit(exitCode)
}

// by Claude
func formatNumber(n int) string {
	// Convert the number to a string
	str := strconv.Itoa(n)

	// If the number is less than 1000, no formatting needed
	if len(str) <= 3 {
		return str
	}

	// Start from the end and work backwards
	var result strings.Builder
	for i, char := range str {
		// Add comma every 3 digits from the right
		if i > 0 && (len(str)-i)%3 == 0 {
			result.WriteRune(',')
		}
		result.WriteRune(char)
	}

	return result.String()
}

func showDownloadCounts(user, project string, markdown bool) int {
	url := githubAPIURL + user + "/" + project + "/releases"

	// Always print URL regardless of mode
	//	fmt.Printf("API URL: %s\n\n", url)

	// Create a new request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatalf("Error creating request: %v", err)
	}

	// Set User-Agent header
	req.Header.Set("User-Agent", userAgent)

	// Make the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Error reading response: %v", err)
	}

	// Check if response is an empty array or error object
	if string(body) == "[]" {
		fmt.Println("No releases found for this project")
		return 1
	}

	// First try to parse as a single object (error case)
	var errorObj map[string]interface{}
	if err := json.Unmarshal(body, &errorObj); err == nil {
		// Check if this is an error message
		if message, exists := errorObj["message"]; exists {
			fmt.Println(apiErrorMessage(resp.StatusCode, user, project, fmt.Sprint(message)))
			return 1
		}
	}

	// Try to parse as array of releases
	var releases []Release
	if err := json.Unmarshal(body, &releases); err != nil {
		fmt.Printf("No valid releases found: %v\n", err)
		return 1
	}

	// Track total downloads
	totalDownloads := 0

	// Get current date for "Generated on" text
	currentTime := time.Now().Format("Jan-02-2006")

	// Display download counts
	if markdown {
		fmt.Println("# Download Counts")
		fmt.Println("| File | Downloads |")
		fmt.Println("| ---- | --------- |")
		for _, release := range releases {
			for _, asset := range release.Assets {
				fmt.Printf("| %s | %d |\n", asset.Name, asset.DownloadCount)
				totalDownloads += asset.DownloadCount
			}
		}
		// Add total downloads row
		if len(releases) > 0 {
			fs := formatNumber(totalDownloads)
			fmt.Printf("\n%sTotal Downloads: %s%s  \n", smallSpanStart, fs, smallSpanEnd)
			fmt.Printf("%sGenerated on: %s%s  \n", smallSpanStart, currentTime, smallSpanEnd)
			fmt.Printf("%sAPI Link: [%s](%s)%s  \n", smallSpanStart, url, url, smallSpanEnd)
			fmt.Printf("%sGenerated with: %s%s  \n\n", smallSpanStart, myUrl, smallSpanEnd)
		}
	} else {
		for _, release := range releases {
			for _, asset := range release.Assets {
				fmt.Printf("%s %d\n", asset.Name, asset.DownloadCount)
				totalDownloads += asset.DownloadCount
			}
		}
		if len(releases) > 0 {
			fmt.Printf("\nTotal Downloads: %d\n", totalDownloads)
		}
		fmt.Printf("\nGenerated on: %s\n", currentTime)
		fmt.Print("Generated with: https://github.com/muquit/githubdownloadcount-go\n\n")
	}

	// Return exit code based on download count
	if totalDownloads > 0 {
		return 0 // Success
	}

	fmt.Println("No downloads found")
	return 1 // No downloads found
}

// fetchReleases returns all releases, following pagination. If the
// GITHUB_TOKEN environment variable is set it is used for the request
// (higher rate limit).
func fetchReleases(user, project string) ([]Release, error) {
	var all []Release
	client := &http.Client{Timeout: 30 * time.Second}
	for page := 1; ; page++ {
		url := fmt.Sprintf("%s%s/%s/releases?per_page=100&page=%d",
			githubAPIURL, user, project, page)
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", userAgent)
		if tok := os.Getenv("GITHUB_TOKEN"); tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			var e struct {
				Message string `json:"message"`
			}
			json.Unmarshal(body, &e)
			return nil, &apiError{Status: resp.StatusCode, Msg: apiErrorMessage(resp.StatusCode, user, project, e.Message)}
		}
		var rels []Release
		if err := json.Unmarshal(body, &rels); err != nil {
			return nil, err
		}
		if len(rels) == 0 {
			break
		}
		all = append(all, rels...)
		if len(rels) < 100 {
			break
		}
	}
	return all, nil
}

// formatRate formats downloads per day with two decimals and commas
// (same as the plot). A rate is an average, so a fraction is meaningful.
func formatRate(v float64) string {
	s := fmt.Sprintf("%.2f", v)
	i := strings.IndexByte(s, '.')
	n, _ := strconv.Atoi(s[:i])
	return formatNumber(n) + s[i:]
}

func releaseTotal(r Release) int {
	n := 0
	for _, a := range r.Assets {
		n += a.DownloadCount
	}
	return n
}

// runAnalysis fetches the releases once, prints the summary and/or the
// change since the last snapshot, and writes the plot if asked.
func runAnalysis(user, project string, summary bool, snapshotFile string, plot bool, plotOut string, noOpen bool) int {
	releases, err := fetchReleases(user, project)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	if len(releases) == 0 {
		fmt.Println("No releases found for this project")
		return 1
	}
	if snapshotFile != "" {
		fmt.Printf("Project:       %s/%s\nSnapshot file: %s\n", user, project, snapshotFile)
	}
	if code := showAnalysis(releases, summary, snapshotFile); code != 0 {
		return code
	}
	if plot {
		if plotOut == "" {
			plotOut = strings.TrimSuffix(snapshotFile, ".json") + ".html"
		}
		if err := writePlot(user, project, releases, snapshotFile+".history.jsonl", plotOut, noOpen); err != nil {
			fmt.Fprintf(os.Stderr, "Error: cannot write the plot: %v\n", err)
			return 1
		}
	}
	return 0
}

// showAnalysis prints the per-release summary and/or the change since
// the last snapshot.
func showAnalysis(releases []Release, summary bool, snapshotFile string) int {
	now := time.Now()

	if summary {
		fmt.Printf("%-14s %-11s %7s %9s %9s\n", "Release", "Published", "Days", "Total", "Per day")
		grand := 0
		for _, r := range releases {
			days := now.Sub(r.PublishedAt).Hours() / 24
			t := releaseTotal(r)
			grand += t
			// under a day old: divide by one day so the rate is not shown as 0
			d := days
			if d < 1 {
				d = 1
			}
			perDay := float64(t) / d
			fmt.Printf("%-14s %-11s %7.0f %9s %9s\n", r.TagName,
				r.PublishedAt.Format("2006-01-02"), days, formatNumber(t), formatRate(perDay))
		}
		fmt.Printf("\nTotal downloads: %s\n", formatNumber(grand))
		fmt.Println("(per day = lifetime average, so a new release is skewed by its first days)")
	}

	if snapshotFile != "" {
		if err := os.MkdirAll(filepath.Dir(snapshotFile), 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		cur := Snapshot{Version: snapshotVersion, Taken: now, Counts: map[string]int{}}
		for _, r := range releases {
			for _, a := range r.Assets {
				cur.Counts[r.TagName+"/"+a.Name] = a.DownloadCount
			}
		}
		curTotal := 0
		for _, c := range cur.Counts {
			curTotal += c
		}
		var prev Snapshot
		if data, err := os.ReadFile(snapshotFile); err == nil {
			if err := json.Unmarshal(data, &prev); err != nil {
				fmt.Fprintf(os.Stderr, "Error: cannot parse %s: %v\n", snapshotFile, err)
				return 1
			}
		}
		if prev.Counts != nil && prev.Version != snapshotVersion {
			fmt.Printf("\nThe old snapshot used an older format (it undercounted files that share a name\n" +
				"across releases), starting a new baseline.\n")
			prev = Snapshot{}
		}
		if prev.Counts == nil {
			fmt.Printf("\nNo previous snapshot, saving %s\n", snapshotFile)
			fmt.Printf("Total downloads: %s\n", formatNumber(curTotal))
		} else {
			hours := now.Sub(prev.Taken).Hours()
			fmt.Printf("\nChange since %s (%.1f hours ago)\n", prev.Taken.Format("2006-01-02 15:04"), hours)
			type row struct {
				name  string
				delta int
			}
			var rows []row
			total := 0
			for name, c := range cur.Counts {
				// asset not in the old snapshot counts from 0
				if d := c - prev.Counts[name]; d != 0 {
					rows = append(rows, row{name, d})
					total += d
				}
			}
			sort.Slice(rows, func(i, j int) bool { return rows[i].delta > rows[j].delta })
			for _, r := range rows {
				fmt.Printf("  %+6d  %s\n", r.delta, r.name)
			}
			if len(rows) == 0 {
				fmt.Println("  no change")
			}
			if hours >= 1 {
				fmt.Printf("Total: %+d, %.1f/day\n", total, float64(total)/(hours/24))
			} else {
				fmt.Printf("Total: %+d (too soon for a rate)\n", total)
			}
			fmt.Printf("Total downloads: %s\n", formatNumber(curTotal))
		}
		appendHistory(snapshotFile+".history.jsonl", prev, cur)
		data, _ := json.MarshalIndent(cur, "", "  ")
		if err := os.WriteFile(snapshotFile, data, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error: cannot write %s: %v\n", snapshotFile, err)
			return 1
		}
	}
	return 0
}

// appendHistory appends the current snapshot as one JSON line to the
// history file so a time series builds up over repeated runs. If the
// history does not exist yet but a previous snapshot does, the previous
// snapshot is written first so it is not lost.
func appendHistory(path string, prev, cur Snapshot) {
	_, statErr := os.Stat(path)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: cannot write history %s: %v\n", path, err)
		return
	}
	defer f.Close()
	if statErr != nil && prev.Counts != nil {
		if b, err := json.Marshal(prev); err == nil {
			f.Write(append(b, '\n'))
		}
	}
	if b, err := json.Marshal(cur); err == nil {
		f.Write(append(b, '\n'))
	}
}

// apiErrorMessage turns a GitHub API failure into a message that says
// what to do about the common cases.
func apiErrorMessage(status int, user, project, msg string) string {
	switch status {
	case http.StatusNotFound:
		return fmt.Sprintf("%s/%s not found on GitHub. Check the spelling of -user and -project "+
			"(a private repository also needs GITHUB_TOKEN to be set).", user, project)
	case http.StatusForbidden, http.StatusTooManyRequests:
		return fmt.Sprintf("GitHub API error (%d): %s. This is usually the rate limit "+
			"(60 requests per hour without a token); set GITHUB_TOKEN to raise it.", status, msg)
	}
	return fmt.Sprintf("GitHub API error (%d): %s", status, msg)
}
