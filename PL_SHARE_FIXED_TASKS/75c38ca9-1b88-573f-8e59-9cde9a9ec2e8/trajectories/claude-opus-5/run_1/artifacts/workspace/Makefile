# python-markdown2 Makefile
SHELL=/bin/bash

.PHONY: all
all:
	go build ./...

.PHONY: test
test:
	go test ./...

.PHONY: fmt
fmt:
	gofmt -l -w .

.PHONY: vet
vet:
	go vet ./...

.PHONY: clean
clean:
	go clean ./...

.PHONY: versioncheck
versioncheck:
	[[ `grep '^const Version = ' markdown2.go | cut -d'"' -f2` \
	    == `grep '^## ' CHANGES.md | head -1 | awk '{print $$3}'` ]]
	@echo Version check ok.
