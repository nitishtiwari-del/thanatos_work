# Starting code: upstream oppiliappan/eva at the task's base_commit. Only that commit is fetched, so later upstream
# history never reaches the agent. Node.js 22 (with npm) comes from the pinned base image; there is no Rust toolchain.
FROM node:22-bookworm@sha256:0557ac14e0d45d02ed563067b82856ca5e7aa3437fa28d98d4350ea9c3d9494a AS source
ARG REPO=https://github.com/oppiliappan/eva.git
ARG COMMIT=41ae2455085c10978c5d93be4e6b139682396eb0
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

# Read-only reference: the sources of the crates whose behaviour the original binary shows on the command line and
# in the REPL (versions pinned by its Cargo.lock), for reading only. They are fetched here, at image build time,
# so the task itself runs offline.
FROM rust:1.88-bookworm@sha256:af306cfa71d987911a781c37b59d7d67d934f49684058f96cf72079c3626bfe0 AS crates
COPY --from=source /src/ /src/
RUN set -eux; \
    cd /src; \
    cargo vendor --locked /vendor >/dev/null; \
    mkdir -p /opt/rust-src; \
    for c in clap clap_builder clap_lex strsim rustyline directories; do \
      cp -a "/vendor/$c" "/opt/rust-src/$c"; \
    done

FROM node:22-bookworm@sha256:0557ac14e0d45d02ed563067b82856ca5e7aa3437fa28d98d4350ea9c3d9494a AS environment
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 NPM_CONFIG_UPDATE_NOTIFIER=false NPM_CONFIG_FUND=false NPM_CONFIG_AUDIT=false
RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends python3 git curl ca-certificates bash procps tmux; \
    rm -rf /var/lib/apt/lists/*
COPY --from=crates /opt/rust-src/ /opt/rust-src/
COPY --from=source /src/ /workspace/
RUN chmod -R a+rwX /workspace && chmod -R a+rX /opt/rust-src && git config --system --add safe.directory /workspace
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
