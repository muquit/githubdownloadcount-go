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

See @EXAMPLES@ for more.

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
