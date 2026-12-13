##
# Makefile for githubdownloadcount-go, modeled on the mailsend-go Makefile.
# Requires go-xbuild-go to build for all platforms and to release.

PROGNAME := githubdownloadcount-go
PROGNAME_WIN := $(PROGNAME).exe
PROGNAME_PI := $(PROGNAME)-raspberry-pi
PROGNAME_PI_JESSIE := $(PROGNAME)-raspberry-pi-jessie
VERSION := $(shell cat VERSION)
# the program prints the version from the VERSION file (injected without the "v")
LDFLAGS := -ldflags "-w -s -X main.version=$(VERSION:v%=%)"
BUILD_OPTIONS := -trimpath
BINDIR= /usr/local/bin
CP= /bin/cp -v
OS= $(shell go env GOOS)

.PHONY: all build_all native linux mac windows pi pijessie vet test \
        install release mk_release_notes docs doc gen_usage check_github_token tidy vulncheck-install vulncheck clean help

# cross compile for all platforms in platforms.txt; creates ./bin
all: build_all

# use go-xbuild-go
build_all: native
	@echo "- Building for all selected platforms ..."
	/bin/rm -f bin/*
	go-xbuild-go -skip-brew -skip-brew-push -build-args '$(BUILD_OPTIONS) $(LDFLAGS)'
	@echo ""

$(PROGNAME): native

native:
	@echo "- Building $(PROGNAME)"
	go build $(BUILD_OPTIONS) $(LDFLAGS) -o $(PROGNAME)
	/bin/ls -lt $(PROGNAME)
	@echo ""

linux:
	@echo "- Building $(PROGNAME)_linux"
	@CGO_ENABLED=0 GOOS=linux go build $(BUILD_OPTIONS) $(LDFLAGS) -o $(PROGNAME)_linux
	/bin/ls -lt $(PROGNAME)_linux
	@echo ""

windows:
	@echo "- Building $(PROGNAME_WIN) for Windows amd64"
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build $(BUILD_OPTIONS) $(LDFLAGS) -o $(PROGNAME_WIN)
	/bin/ls -lt $(PROGNAME_WIN)
	@echo ""

mac:
	@echo "- Building $(PROGNAME) for Mac amd64"
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build $(BUILD_OPTIONS) $(LDFLAGS) -o $(PROGNAME)_mac
	/bin/ls -lt $(PROGNAME)_mac
	@echo ""

pi:
	@echo "- Building $(PROGNAME) for raspberry pi"
	GOOS=linux GOARCH=arm GOARM=7 go build $(BUILD_OPTIONS) $(LDFLAGS) -o $(PROGNAME_PI)
	/bin/ls -lt $(PROGNAME_PI)
	@echo ""

pijessie:
	@echo "- Building $(PROGNAME) for raspberry pi jessie"
	GOARM=6 GOARCH=arm GOOS=linux go build $(BUILD_OPTIONS) $(LDFLAGS) -o $(PROGNAME_PI_JESSIE)
	/bin/ls -lt $(PROGNAME_PI_JESSIE)
	@echo ""

vet:
	go vet ./...

test: vet
	go test ./...

install:
	$(CP) $(PROGNAME) $(BINDIR)

# generate release_notes.md (read by go-xbuild-go -release) from ./bin
mk_release_notes:
	./scripts/mk_release_notes.sh

# publish the release in ./bin to GitHub (build first with: make)
release: mk_release_notes
	@test -n "$(GITHUB_TOKEN)" || { echo "GITHUB_TOKEN is not set"; exit 1; }
	go-xbuild-go --release \
		-skip-brew \
		-skip-brew-push

# check if GITHUB_TOKEN is valid
check_github_token:
	@curl -s -H "Authorization: token $(GITHUB_TOKEN)" \
		https://api.github.com/user | jq '{login, name, type}'
	@curl -sI -H "Authorization: token $(GITHUB_TOKEN)" \
		https://api.github.com/user | grep -i x-oauth-scopes

# regenerate the usage block in docs/usage.md from the binary's own -h
gen_usage:
	./scripts/gen_usage.sh

# generate README.md and ChangeLog.md from the files in docs/
docs: native gen_usage
	markdown-toc-go -i docs/README.md \
		-o ./README.md --glossary docs/glossary.txt -f
	markdown-toc-go -i docs/ChangeLog.md \
		-o ./ChangeLog.md --glossary docs/glossary.txt -f -no-credit

doc: docs

tidy:
	go mod tidy

# install/rebuild govulncheck with the current Go toolchain. Must be rerun
# after upgrading Go, otherwise govulncheck fails to load packages
vulncheck-install:
	go install golang.org/x/vuln/cmd/govulncheck@latest
	govulncheck --version

vulncheck:
	@command -v govulncheck >/dev/null || \
		{ echo "govulncheck not found, run: make vulncheck-install"; exit 1; }
	govulncheck -show verbose ./...

help:
	@echo "============================================================"
	@echo " make          - build binaries for all platforms (go-xbuild-go),"
	@echo "                 output in ./bin. Also builds the native binary."
	@echo " make native   - build only for this machine (used by scripts/)"
	@echo " make linux    - build linux binary"
	@echo " make mac      - build mac binary"
	@echo " make windows  - build 64 bit windows binary"
	@echo " make pi       - build raspberry pi binary"
	@echo " make test     - go vet, then go test"
	@echo " make docs     - generate README.md and ChangeLog.md from docs/"
	@echo " make install  - copy the binary to $(BINDIR)"
	@echo " make mk_release_notes - write release_notes.md from ./bin"
	@echo " make release  - publish ./bin to GitHub (needs GITHUB_TOKEN)"
	@echo " make vulncheck-install - install/rebuild govulncheck"
	@echo " make vulncheck         - run govulncheck"
	@echo " make clean"
	@echo "============================================================"

clean:
	/bin/rm -f $(PROGNAME) $(PROGNAME_WIN) $(PROGNAME)_* $(PROGNAME_PI) $(PROGNAME_PI_JESSIE) *.bak
