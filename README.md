# Table Of Contents
- [Introduction](#introduction)
- [Latest Version v1.0.5](#latest-version-v105)
- [Features](#features)
- [Live Demo](#live-demo)
- [Installation](#installation)
  - [Download pre-built binaries](#download-pre-built-binaries)
  - [Build from source](#build-from-source)
- [Seeing the current rate](#seeing-the-current-rate)
  - [Plotting](#plotting)
  - [Run as a web server](#run-as-a-web-server)
  - [Static page](#static-page)
- [Usage](#usage)
  - [Options](#options)
  - [Examples](#examples)
  - [Exit Codes](#exit-codes)
- [License (MIT)](#license-mit)
- [Credits](#credits)

# Introduction

`githubdownloadcount-go` is a simple tool to display download counts for GitHub release assets. It
lets you track how many times your release assets have been downloaded, and
can generate output in plain text and markdown table format. It can also draw
charts, run as a web server, or write a static page you can host on
[GitHub Pages](https://pages.github.com/).

This tool is a [go](https://go.dev/) port of my original Ruby script
[github-download-count](https://github.com/muquit/githubdownloadcount)
with enhancements for improved error handling and markdown output.

To see the download stats of your repo, from a clone of it, run:

```bash
githubdownloadcount-go -plot
```

It takes the user and project from the `origin` remote, then opens a page with
charts in your browser. For another project add `-user X -project Y`.

No install? Host the page yourself and look up any repo from the browser, see
[Static page](#static-page).

gethub's web interface doesn't make it easy to see total download statistics
across releases. `githubdownloadcount-go` provides a quick way to check how popular your
releases are and can be easily integrated into CI/CD pipelines or
documentation generation workflows.


# Latest Version v1.0.5

The latest version is v1.0.5. Please look at [ChangeLog.md](ChangeLog.md) for details


# Features

* Display download counts for all assets across all releases
* Generate markdown tables for README files
* Per-release summary with age and downloads/day (see [details](#seeing-the-current-rate))
* Charts in one HTML page (see [details](#plotting))
* Web server that asks for a user and project (see [details](#run-as-a-web-server))
* Static page you can host on [GitHub Pages](https://pages.github.com/) (see [details](#static-page))
* Exit status 0 if downloads exist, 1 if none
etc.


# Live Demo

A copy of the static page is hosted on [GitHub Pages](https://pages.github.com/):
[https://muquit.github.io/githubdownloadcount-go/](https://muquit.github.io/githubdownloadcount-go/)

Enter a GitHub user and project to see the charts. The page runs in your
browser and fetches the releases from the GitHub API, so the limit of 60
requests an hour is counted against your IP address. To host your own copy, see
[Static page](#static-page).


# Installation

## Download pre-built binaries

Download a pre-built binary from the [releases](https://github.com/muquit/githubdownloadcount-go/releases) page.

## Build from source

```bash
# Clone the repository
git clone https://github.com/muquit/githubdownloadcount-go.git

# Build the binary
cd githubdownloadcount-go
go build -o githubdownloadcount-go
```

To create binaries for various platforms:

* Look at `platforms.txt` and uncomment platforms of your choice, then type:

```bash
./go-xbuild.sh
or
go-xbuild-go
```

Please have a look at [go-xbuild](https://github.com/muquit/go-xbuild) or [go-xbuild-go](https://github.com/muquit/go-xbuild-go) to cross compile go
projects without pain.

See [examples.md](examples.md) for worked examples with explanations of the output.


# Seeing the current rate

GitHub only reports cumulative counts, so a single run cannot tell you
whether downloads are speeding up. Two options help:

```bash
# per-release totals, age in days and lifetime downloads/day
./githubdownloadcount-go -user=username -project=projectname -summary

# save counts, then run again later (cron works well) to see the change
# and downloads/day since the previous run
./githubdownloadcount-go -user=username -project=projectname -snapshot=counts.json
```

All releases are fetched (paginated). Set `GITHUB_TOKEN` to use
authenticated requests and a higher API rate limit.

## Plotting

One flag does the daily routine: it updates the snapshot, prints the change
since the last run, writes one self-contained HTML page and opens it in your
browser. It works for any public GitHub project with releases, not only your own.

```bash
./githubdownloadcount-go -user username -project projectname -plot
```

- The page has hover tooltips and table views, follows the system dark mode,
  and needs no server or internet access to view. Three charts: downloads/day
  between your checks, downloads/day per release (lifetime average), and
  downloads per file for the newest release.
- Snapshot, history and page are kept per project in `~/.githubdownloadcount/`
  (`user-project.json`, `.json.history.jsonl`, `.html`). Use `-snapshot FILE` to
  choose another snapshot (the page goes next to it), `-o FILE` to choose the
  page, `-no-open` to skip the browser. `-summary` adds the per-release table.
- If you omit both `-user` and `-project`, the `origin` git remote of the
  current directory is used.
- Every run appends to the history file. The first chart needs two runs at least
  3 hours apart (closer runs are merged), so run it once a day.
- No other programs are needed. The browser is opened with `open` (macOS),
  `xdg-open` (Linux) or `rundll32` (Windows); if that fails you are told and can
  open the file by hand.

Only release assets are counted (not source archives, clones or module
downloads). Unauthenticated API requests are limited to 60 an hour; set
`GITHUB_TOKEN` for more or for private repos.


## Run as a web server

```bash
./githubdownloadcount-go -serve              # http://localhost:9495/
./githubdownloadcount-go -serve -port 9000 -listen 127.0.0.1
```

Serves a page that asks for a GitHub user and project; Submit shows the same
plot page as `-plot` (which has the form at the top, so one tab is enough to
look at several projects). `/plot?user=X&project=Y` can be bookmarked.

- `-port` (default 9495) and `-listen` (default `0.0.0.0`, all interfaces; use
  `127.0.0.1` to allow only this machine). `-no-open` does not open the browser
  at startup. Stop it with Ctrl-C.
- With the default `-listen` the server is reachable from other machines, and
  everyone who can reach it uses your GitHub API quota (60 requests an hour
  without `GITHUB_TOKEN`). Results are cached for 10 minutes per project.
- Only GET and HEAD are accepted, names are checked against what GitHub
  allows, and requests have timeouts.
- The server never writes anything, so visitors cannot fill your disk. For the
  same reason the "between checks" chart (built from the history that `-plot`
  and `-snapshot` record) is not shown on served pages; use `-plot` for it.


## Static page

```bash
./githubdownloadcount-go -static -o index.html -no-open
```

Writes one self-contained HTML file with the same form and charts as `-serve`.
The page fetches the releases from the GitHub API in the visitor's browser, so
no server is needed: copy `index.html` to [GitHub Pages](https://pages.github.com/), S3 or any web server.

- Open `index.html?user=X&project=Y` to go straight to a project (bookmarkable).
  `-user X -project Y` makes that project the default when the URL has none.
- The 60 requests an hour limit is counted per visitor's IP address, not on the
  host. People behind one shared IP (office, VPN) share it. A static page cannot
  hold a `GITHUB_TOKEN`; use `-serve` for that.
- No "between checks" chart, as with `-serve`.
- A Content-Security-Policy tag restricts the page to `api.github.com`.

The older helper scripts in `scripts/` (`morning.sh`, `download_check.sh`,
`download_plot.py`) do the same with bash and Python 3; `-plot` replaces them.



# Usage

```bash
./githubdownloadcount-go --user=username --project=projectname [options]
```

## Options

<!-- BEGIN GENERATED USAGE: DO NOT EDIT BY HAND, run scripts/gen_usage.sh -->
```
./githubdownloadcount-go v1.0.5
A program to display github download count for a project
Usage: ./githubdownloadcount-go options
Where the options are:
  -listen string
    	With -serve: address to listen on (use 127.0.0.1 to allow only this machine) (default "0.0.0.0")
  -markdown
    	Output as markdown table
  -no-open
    	With -plot, -static or -serve: do not open the browser
  -o string
    	With -plot or -static: write the page to this file (default: next to the snapshot, .html)
  -plot
    	Update the snapshot (default ~/.githubdownloadcount/user-project.json), then write an HTML page with charts and open it in the browser
  -port int
    	With -serve: port to listen on (default 9495)
  -project string
    	Name of the github project
  -serve
    	Run as a web server: a page asks for a user and project and shows the plots
  -snapshot string
    	Compare with the counts saved in this file, show the change and rate since then, then update the file
  -static
    	Write a static HTML page (default index.html, or -o) that fetches the releases in the browser, so it can be hosted anywhere. -user and -project are optional defaults
  -summary
    	Show per-release totals with age and downloads/day
  -user string
    	Name of the github user
  -version
    	Show version information
```
<!-- END GENERATED USAGE -->

## Examples

Basic usage:

```bash
./githubdownloadcount-go --user=muquit --project=mailsend-go
```

Output as markdown table:

```bash
./githubdownloadcount-go --user=muquit --project=mailsend-go --markdown
```

Sample output:

```
| File | Downloads |
| ---- | --------- |
| mailsend-go_1.0.1_linux_64-bit.deb | 1234 |
| mailsend-go_1.0.1_macOS_64-bit.tar.gz | 5678 |
| mailsend-go_1.0.1_windows_64-bit.zip | 9012 |
```

See [examples.md](examples.md) for more.

## Exit Codes

- `0`: Success (downloads found)
- `1`: No downloads found or error occurred

This allows for easy integration with scripts:

```bash
./githubdownloadcount-go --user=muquit --project=mailsend-go
if [ $? -eq 0 ]; then
    echo "Downloads found!"
else
    echo "No downloads found or an error occurred."
fi
```


# License (MIT)

MIT. See the [LICENSE.txt](LICENSE.txt) file for details.

# Credits

* Developed with [Claude Code](https://claude.com/claude-code), working under my guidance and instructions.


---
<sub>TOC/glossary expansion by https://github.com/muquit/markdown-toc-go v1.0.6 on Dec-12-2026</sub>
