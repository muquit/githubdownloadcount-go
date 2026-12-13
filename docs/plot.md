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
