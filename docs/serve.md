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
