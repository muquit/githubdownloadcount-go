## Static page

```bash
./githubdownloadcount-go -static -o index.html -no-open
```

Writes one self-contained HTML file with the same form and charts as `-serve`.
The page fetches the releases from the GitHub API in the visitor's browser, so
no server is needed: copy `index.html` to @GITHUB_PAGES@, S3 or any web server.

- Open `index.html?user=X&project=Y` to go straight to a project (bookmarkable).
  `-user X -project Y` makes that project the default when the URL has none.
- The 60 requests an hour limit is counted per visitor's IP address, not on the
  host. People behind one shared IP (office, VPN) share it. A static page cannot
  hold a `GITHUB_TOKEN`; use `-serve` for that.
- No "between checks" chart, as with `-serve`.
- A Content-Security-Policy tag restricts the page to `api.github.com`.

The older helper scripts in `scripts/` (`morning.sh`, `download_check.sh`,
`download_plot.py`) do the same with bash and Python 3; `-plot` replaces them.
