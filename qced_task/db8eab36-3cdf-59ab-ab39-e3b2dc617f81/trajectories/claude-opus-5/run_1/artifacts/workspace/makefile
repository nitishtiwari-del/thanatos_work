# Python-Markdown makefile

.PHONY : help
help:
	@echo 'Usage: make <subcommand>'
	@echo ''
	@echo 'Subcommands:'
	@echo '    install       Install the markdown binary locally'
	@echo '    deploy        Publish a new release to crates.io'
	@echo '    build         Build a release binary'
	@echo '    package       Build a source distribution'
	@echo '    test          Run all tests'
	@echo '    lint          Check formatting and run clippy'
	@echo '    clean         Clean up the source directories'

.PHONY : install
install:
	cargo install --path .

.PHONY : deploy
deploy:
	cargo publish

.PHONY : build
build:
	cargo build --release

.PHONY : package
package:
	cargo package

.PHONY : test
test:
	cargo test

.PHONY : lint
lint:
	cargo fmt --all --check
	cargo clippy --all-targets -- --deny warnings

.PHONY : clean
clean:
	cargo clean
	rm -f test-output.html
	rm -f *.bak
	rm -f *.swp
	# git clean -dfx'
