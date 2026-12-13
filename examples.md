# Examples

Worked examples for `githubdownloadcount-go`. Outputs marked *(real)* were captured on 2026-11-07 and are
trimmed; numbers will differ when you run them.

Everything here works for **any public GitHub project that has releases**, not
only your own. Only **release assets** (files attached to a release) are
counted. Source-code archives, `git clone`s and `go get` are not.

- [What GitHub reports, and what it doesn't](#what-github-reports-and-what-it-doesnt)
- [1. Basic counts](#1-basic-counts)
- [2. Markdown output](#2-markdown-output)
- [3. Per-release summary](#3-per-release-summary-summary)
- [4. Change since the last run](#4-change-since-the-last-run-snapshot)
- [5. The daily routine](#5-the-daily-routine--plot)
- [6. The plot](#6-the-plot-page)
- [7. Reading the numbers](#7-reading-the-numbers)
- [8. Errors](#8-errors)
- [9. Files, environment, API limits](#9-files-environment-api-limits)

## What GitHub reports, and what it doesn't

GitHub's API only gives a **cumulative count per asset**. There are no
timestamps and no history. So a single run can tell you how many downloads a
file has had in total, but not whether downloads are speeding up. The
`-summary` and `-snapshot` options exist to work around that:

| You want to know | Use | Based on |
|---|---|---|
| Total per file | plain run | the API |
| Average per day over a release's life | `-summary` | total / age |
| What happened since I last looked | `-snapshot` | difference between two runs |
| A trend over days | `-plot` | the history file built from your runs |

## 1. Basic counts

```bash
githubdownloadcount-go -user muquit -project mailsend-go
```

One line per asset (`name count`), newest release first, then a total *(real,
trimmed)*:

```
mailsend-go-v1.0.14-checksums.txt 25
mailsend-go-v1.0.14-darwin-amd64.d.tar.gz 26
mailsend-go-v1.0.14-linux-amd64.d.tar.gz 57
mailsend-go-v1.0.14-windows-386.d.zip 63
mailsend-go-v1.0.14-windows-amd64.d.zip 164
...
Total Downloads: 70795
```

The exit code is 0 if there are any downloads, 1 if the project has no
downloads or no releases, so it can be used in scripts.

## 2. Markdown output

```bash
githubdownloadcount-go -user muquit -project mailsend-go -markdown > downloads.md
```

Prints a `# Download Counts` heading, a `| File | Downloads |` table, the total
and the generation date. It is meant to be pasted into a README or a docs page.

## 3. Per-release summary (`-summary`)

```bash
githubdownloadcount-go -user muquit -project mailsend-go -summary
```

*(real, trimmed)*

```
Release        Published      Days     Total   Per day
v1.0.14        2026-10-28       12       431     34.82
v1.0.13        2026-09-30       41       798     19.46
v1.0.12        2026-05-17      176     2,266     12.86
v1.0.11        2026-04-04      219       589      2.69
...
v1.0.10        2020-12-06     2164    49,599     22.92

Total downloads: 70,871
```

- **Days** is the age of the release. **Per day** is `Total / Days`, shown with two
  decimals (a rate is an average, so a fraction is meaningful; a slow project such
  as one with 148 downloads in 7 years shows 0.05): a *lifetime average*, not a current rate.
- A release under one day old is divided by one day (otherwise a brand-new
  release with thousands of downloads would show 0.00).
- A new release's average is inflated by its launch burst, so compare young and
  old releases with care. v1.0.10 above has been out for six years, so its
  22.92 hides a much busier first few weeks.
- Every release is listed (the API is paginated; the tool follows all pages).

## 4. Change since the last run (`-snapshot`)

```bash
githubdownloadcount-go -user muquit -project mailsend-go -snapshot ~/counts.json
```

**First run.** Saves the current counts and nothing else:

```
No previous snapshot, saving /Users/you/counts.json
```

**Later runs.** Compare against the saved counts, print what changed, then
update the file. This is how you see a real recent rate. For example, ripgrep a
couple of minutes after a previous run (trimmed; files are shown as
`release/file`, so a file name that appears in several releases is not
confused with itself):

```
     +39  15.1.0/ripgrep-15.1.0-x86_64-unknown-linux-musl.tar.gz.sha256
     +29  15.2.0/ripgrep-15.2.0-aarch64-unknown-linux-musl.tar.gz
     +25  14.1.0/ripgrep-14.1.0-x86_64-unknown-linux-musl.tar.gz
     ...
Total: +136 (too soon for a rate)
Total downloads: 71,539,720
```

- Each line is the number of **new downloads** of that asset since the last
  run, largest first. Assets with no change are not listed.
- `Total: +136` is the number of **new** downloads since the last run.
  `Total downloads: 71,539,720` is the **grand total** of all files in all
  releases, the same number the plain CLI prints and the plot shows at the top.
  (The first run prints only the grand total.)
- If the previous run was 1+ hours ago you also get a rate, such as
  `Total: +104, 52.0/day`. Within an hour it says "too soon for a rate".
- A file that did not exist in the previous snapshot (a new release) counts from
  zero.
- `-summary` and `-snapshot` can be combined.

Each `-snapshot` run also appends the counts to `<snapshot>.history.jsonl`
(one JSON object per line). That file is what the plot's trend chart reads.

If you have a snapshot from an earlier version of the tool (before snapshot
format 2), the next run says so and starts a new baseline. The old format
keyed files by name only, so a name used by several releases (for example
`mailsend-go_linux_64-bit.rpm`) was counted once instead of three times and the
total came out about 400 too low. History lines in the old format are ignored
by the plot.

## 5. The daily routine (`-plot`)

```bash
githubdownloadcount-go -user muquit -project mailsend-go -plot
```

One command that runs the snapshot check (section 4), writes the plot page and
opens it (section 6). `-summary` adds the per-release table, `-no-open` writes
the page without opening a browser. Output *(real)*:

```
Project:       muquit/mailsend-go
Snapshot file: /Users/you/.githubdownloadcount/muquit-mailsend-go.json

Change since 2026-11-07 21:56 (0.0 hours ago)
  no change
Total: +0 (too soon for a rate)

wrote /Users/you/.githubdownloadcount/muquit-mailsend-go.html
```

Run it once a day (or whenever you're curious). The first run for a project
saves a baseline; useful data appears from the second run on.

Inside a git checkout you can leave out `-user` and `-project`; they are taken
from the `origin` remote. Without `-plot`, `-snapshot FILE` gives the text
check only.

### Trying other projects

Any public project with releases works. Each gets its own snapshot, history and
plot, so they do not interfere:

```bash
githubdownloadcount-go -plot -user BurntSushi -project ripgrep
githubdownloadcount-go -plot -user junegunn -project fzf
githubdownloadcount-go -plot -user muquit -project mailsend
```

A project can be much bigger than you expect. ripgrep's total was 71.5 million
*(real)* against 70,795 for mailsend-go.

## 6. The plot page

```bash
githubdownloadcount-go -user muquit -project mailsend-go -plot
```

Writes one self-contained HTML file (no server, no internet needed to view it,
works in dark mode) and opens it with `open` (macOS), `xdg-open` (Linux) or `rundll32` (Windows). It has three charts; each shows a
tooltip on hover or keyboard focus and has a "Table view" with the same numbers:

1. **Download rate/day, between checks.** One bar per interval between your
   `-snapshot` runs: the increase in total downloads divided by the time
   between them. This is the trend chart. It says "No history yet" until you
   have two runs at least 3 hours apart (closer runs are merged, because rates
   over short gaps are noise).
2. **Download rate/day, by release.** The lifetime averages from section 3.
3. **Downloads by file, newest release.** Which platforms and files people (or
   bots) fetch. For mailsend-go v1.0.14 the Windows zips dominate: 164 and 63,
   against 57 for linux-amd64 *(real)*.

Options: `-o file.html` chooses the output path (default
`~/.githubdownloadcount/user-project.html`); `-no-open` skips the browser.

## 7. Reading the numbers

Download counts include **automated downloads**, so they are not all people:

- **Package-manager validation.** winget's validation pipeline downloads new
  versions' installers, sometimes several times for one release.
- **Checksum files.** Package builds and CI fetch `.sha256` / `checksums.txt`
  files constantly. In the ripgrep example the top "new download" line was a
  `.sha256` file, ahead of the binaries.
- **CI pinned to old versions.** Releases from years ago keep getting
  downloads (ripgrep 13.0.0 and 14.1.0 both did, within the same few minutes).
- **Scanners and mirrors**, especially right after a release.

How to read a daily change, for a project of your own:

| Where the increase is | Likely cause |
|---|---|
| Windows zips and checksum files | winget validation or scanners (or real winget installs) |
| `linux-amd64` on an older release | CI or Docker pulls pinned to that release |
| Spread evenly across platforms | ordinary use |

Two cautions. A new release's first days always look unusually busy. And a rate
is only meaningful over the gap between two of your own runs, since GitHub does
not record when a download happened.

## 8. Errors

A misspelt project *(real)*:

```
$ githubdownloadcount-go -user torvalds -project linu
torvalds/linu not found on GitHub. Check the spelling of -user and -project (a private repository also needs GITHUB_TOKEN to be set).
```

A project that exists but publishes no release files, such as `torvalds/linux`
(it has git tags but no GitHub Releases) *(real)*:

```
No releases found for this project
```

Rate limiting (HTTP 403 or 429) prints a hint about `GITHUB_TOKEN`. This message
has not been triggered in testing. All of these exit with code 1.

`-user` and `-project` are both required, or neither (then the git remote is
used), but not just one of them.

## 9. Files, environment, API limits

| Item | Details |
|---|---|
| `~/.githubdownloadcount/user-project.json` | latest snapshot (counts and time) |
| `~/.githubdownloadcount/user-project.json.history.jsonl` | one line per run, feeds the trend chart |
| `~/.githubdownloadcount/user-project.html` | the last plot |
| `-snapshot /path.json` | use a different snapshot file (the history file and the page sit next to it) |
| `GITHUB_TOKEN` | optional; used for API requests |

**API limit.** Without a token GitHub allows 60 requests per hour per IP. A
`-plot` run uses 1 request (more only for projects with over 100 releases). The limit
is shared by everything on your network address, so many projects in a row can
hit it. A `GITHUB_TOKEN` raises the limit and also lets you read private
repositories you can access.

To start over for a project, delete its three files in
`~/.githubdownloadcount/`; the next run saves a new baseline.
