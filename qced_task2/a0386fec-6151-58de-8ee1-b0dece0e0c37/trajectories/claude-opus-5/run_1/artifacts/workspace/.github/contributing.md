# Contributing

There are a few steps to take to get twig-go building in your environment.

## Requirements

In order to work on twig-go you will need Go 1.27 or newer. The library has no
dependencies.

## Building

1. Fork and clone the twig-go git repository.
2. Make your changes to the source files in the root package.
3. Add/update tests in the `*_test.go` files.
4. Run `go build ./...`, `go vet ./...` and `go test ./...` to make sure
   everything still works.
5. Run `gofmt -w .` before committing.

## Contributing

1. If possible, create tests which test your changes. E.g. if you found and
   fixed a bug, create a test which fails in the buggy version.
2. Keep in mind that the library reproduces the behaviour of twig.js 3.0.0,
   including its quirks: a change that makes the output differ from twig.js is
   a breaking change.
3. If possible, rebase your changes to the current master.
4. Tidy up your commit history. It's important to have distinct commits so that
   you can follow development process.
5. Push a branch to your fork on Github and create a pull request.
