# python-markdown2 Makefile
SHELL=/bin/bash

.PHONY: all
all:

.PHONY: test
test:
	go test ./...

.PHONY: testone
testone:
	go test ./... -run TestCases

.PHONY: testredos
testredos:
	go test ./... -run TestReDoS

.PHONY: vet
vet:
	go vet ./...

.PHONY: fmt
fmt:
	gofmt -l .

.PHONY: build
build:
	go build ./...

.PHONY: clean
clean:
	rm -rf build dist
