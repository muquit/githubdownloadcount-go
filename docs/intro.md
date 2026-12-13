# Introduction

@ME@ is a simple tool to display download counts for GitHub release assets. It
lets you track how many times your release assets have been downloaded, and
can generate output in plain text and markdown table format. It can also draw
charts, run as a web server, or write a static page you can host on
@GITHUB_PAGES@.

This tool is a @GO@ port of my original Ruby script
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
across releases. @ME@ provides a quick way to check how popular your
releases are and can be easily integrated into CI/CD pipelines or
documentation generation workflows.
