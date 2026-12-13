# Installation

## Download pre-built binaries

Download a pre-built binary from the @RELEASES@ page.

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

Please have a look at @GO_XBUILD@ or @GO_XBUILD_GO@ to cross compile go
projects without pain.

See @EXAMPLES@ for worked examples with explanations of the output.
