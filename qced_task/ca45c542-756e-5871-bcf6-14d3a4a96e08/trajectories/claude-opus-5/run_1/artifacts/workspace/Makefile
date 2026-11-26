.PHONY: check
check: lint test

.PHONY: test
test:
	cargo test --release

.PHONY: unit
unit:
	cargo test --release --lib

.PHONY: lint
lint:
	cargo fmt --all -- --check
	cargo clippy --all-targets -- -D warnings

.PHONY: fmt
fmt:
	cargo fmt --all

.PHONY: build
build:
	cargo build --release
