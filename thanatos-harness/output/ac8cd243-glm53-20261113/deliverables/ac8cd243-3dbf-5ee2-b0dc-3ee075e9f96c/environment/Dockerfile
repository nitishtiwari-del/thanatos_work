# Starting code: upstream confy (Rust) at the task's base_commit, fetched alone (depth 1) so later upstream
# history never reaches the agent. The task migrates it to JavaScript (Node.js 22, ESM, no npm dependencies).
FROM node:22-bookworm-slim@sha256:c3de60bf2f9dd0ac6370e6117950ff62d6e339527e7472301c9c78a017978392 AS source
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/rust-cli/confy.git
ARG COMMIT=b5319f6a302915109016ffc9a5fa792bcc104f8e
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

# The original crate as a runnable reference outside the workspace: a copy of its sources, every dependency
# of every feature vendored, and a small probe crate (serde_json for printing values), so that
# `cargo test --offline` and `cargo run --offline --no-default-features --features <feature>` work for
# toml_conf, basic_toml_conf, yaml_conf and ron_conf without network access.
FROM rust:1.90-slim-bookworm@sha256:64232e656c058f4468e8d024e990acff04f0fd5a5c0a88a574dc37773d7325c9 AS reference
COPY --from=source /src/ /opt/confy-reference/
RUN rm -rf /opt/confy-reference/.git
COPY <<'EOF' /opt/confy-reference/probe/Cargo.toml
[package]
name = "confy-probe"
version = "0.1.0"
edition = "2024"
publish = false

[dependencies]
confy = { path = "..", default-features = false }
serde = { version = "1", features = ["derive"] }
serde_json = "1"

[features]
default = ["toml_conf"]
toml_conf = ["confy/toml_conf"]
basic_toml_conf = ["confy/basic_toml_conf"]
yaml_conf = ["confy/yaml_conf"]
ron_conf = ["confy/ron_conf"]
EOF
COPY <<'EOF' /opt/confy-reference/probe/src/main.rs
// Minimal probe of the original confy crate. Build it with exactly one feature, for example:
//   cargo run --offline --no-default-features --features yaml_conf -- /tmp/probe/example.yml
use serde::{Deserialize, Serialize};

#[derive(Debug, Default, Serialize, Deserialize)]
struct ExampleConfig {
    name: String,
    count: usize,
}

fn main() {
    let path = std::env::args().nth(1).expect("usage: confy-probe <config file>");
    match confy::load_path::<ExampleConfig>(&path) {
        Ok(cfg) => println!("{}", serde_json::to_string(&cfg).unwrap()),
        Err(e) => {
            println!("error: {e}");
            if let Some(source) = std::error::Error::source(&e) {
                println!("source: {source}");
            }
        }
    }
}
EOF
RUN set -eux; \
    cd /opt/confy-reference; \
    mkdir -p .cargo; \
    cargo vendor -s probe/Cargo.toml vendor > .cargo/config.toml; \
    grep -q 'vendored-sources' .cargo/config.toml; \
    cargo test --offline --no-run; \
    cd probe; \
    for f in toml_conf basic_toml_conf yaml_conf ron_conf; do \
      cargo build --offline --no-default-features --features "$f"; \
    done; \
    cd ..; \
    rm -rf target probe/target

FROM node:22-bookworm-slim@sha256:c3de60bf2f9dd0ac6370e6117950ff62d6e339527e7472301c9c78a017978392
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 \
    RUSTUP_HOME=/usr/local/rustup CARGO_HOME=/usr/local/cargo \
    PATH=/usr/local/cargo/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
RUN apt-get update && apt-get install -y --no-install-recommends python3 git curl ca-certificates bash procps tmux \
    gcc libc6-dev && rm -rf /var/lib/apt/lists/*
COPY --from=reference /usr/local/rustup/ /usr/local/rustup/
COPY --from=reference /usr/local/cargo/ /usr/local/cargo/
COPY --from=reference /opt/confy-reference/ /opt/confy-reference/
COPY --from=source /src/ /workspace/
RUN set -eux; \
    chmod -R a+rwX /opt/confy-reference /usr/local/cargo; \
    git config --system --add safe.directory '*'; \
    test -z "$(git -C /workspace status --porcelain)"; \
    node --version; cargo --version
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
