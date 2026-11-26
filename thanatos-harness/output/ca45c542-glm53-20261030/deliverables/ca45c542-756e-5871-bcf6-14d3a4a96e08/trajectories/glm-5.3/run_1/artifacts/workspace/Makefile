.PHONY: check
check:
	cargo fmt
	cargo clippy --all-targets --fix
	cargo test
	cargo clippy --all-targets

.PHONY: unit
unit:
	cargo test --test test_unit --test test_api --test test_cli

.PHONY: lint
lint:
	cargo fmt --check
	cargo clippy --all-targets
