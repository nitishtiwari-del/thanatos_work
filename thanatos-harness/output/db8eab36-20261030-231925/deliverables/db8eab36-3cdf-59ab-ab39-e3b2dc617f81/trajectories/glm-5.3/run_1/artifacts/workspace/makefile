# Python-Markdown makefile

.PHONY : help
help:
	@echo 'Usage: make <subcommand>'
	@echo ''
	@echo 'Subcommands:'
	@echo '    build         Build the markdown binary'
	@echo '    test          Run all tests'
	@echo '    fmt           Format the sources'
	@echo '    clean         Clean up the build directory'

.PHONY : build
build:
	cargo build --offline

.PHONY : test
test:
	cargo test --offline

.PHONY : fmt
fmt:
	cargo fmt

.PHONY : clean
clean:
	cargo clean
