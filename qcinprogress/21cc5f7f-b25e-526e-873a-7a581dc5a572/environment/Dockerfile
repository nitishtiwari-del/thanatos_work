# Task image for sharkdp/pastel-rust-to-javascript (Harbor 0.24). Every stage builds from public, digest-pinned sources. tests/Dockerfile
# repeats the source and original stages; keep them in sync.

# Starting code: upstream pastel at the task's base commit. Only that commit is fetched, so later upstream history
# never reaches the agent; the checkout keeps its .git with the base commit as HEAD.
FROM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS source
ARG REPO=https://github.com/sharkdp/pastel.git
ARG COMMIT=5e9f9c01fe167f59ecc0888975c7ddc095816ca2
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 --no-tags "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

# The original, runnable offline: the pastel binary built at the base commit from its own lockfile. Only the binary
# leaves this stage: the task image has no Rust toolchain and no crate sources.
FROM public.ecr.aws/docker/library/rust:1.88-bookworm@sha256:af306cfa71d987911a781c37b59d7d67d934f49684058f96cf72079c3626bfe0 AS original
COPY --from=source /src/ /build/pastel/
RUN set -eux; \
    cd /build/pastel; \
    cargo build --release --locked; \
    install -D -m 755 target/release/pastel /opt/reference/bin/pastel; \
    test "$(/opt/reference/bin/pastel --version)" = 'pastel 0.12.0'

# Node.js 22 with its standard library; there is no network, and nothing needs one. The harness runs the agent as uid
# 1000 with HOME=/home/agent; npm keeps its cache and logs there (`npm pack` fails if it cannot create them), so that
# directory must exist for uid 1000, and this build must not run npm as root (that would leave a root-owned
# /tmp/node-compile-cache behind).
FROM public.ecr.aws/docker/library/node:22.20.0-bookworm@sha256:915acd9e9b885ead0c620e27e37c81b74c226e0e1c8177f37a60217b6eabb0d7
ENV npm_config_offline=true npm_config_update_notifier=false npm_config_audit=false npm_config_fund=false
COPY --from=original /opt/reference /opt/reference
COPY --from=source /src/ /workspace/
RUN set -eux; \
    mkdir -p /opt/original; \
    tar -C /workspace --exclude=.git -cf - . | tar -C /opt/original -xf -; \
    test -f /opt/original/Cargo.toml; \
    test ! -e /opt/original/.git; \
    chmod -R a+rX /opt/reference /opt/original; \
    chmod 755 /opt/reference/bin/pastel; \
    chown -R 1000:1000 /workspace; \
    install -d -o 1000 -g 1000 /home/agent; \
    git config --system --add safe.directory /workspace; \
    test "$(git -C /workspace rev-parse HEAD)" = 5e9f9c01fe167f59ecc0888975c7ddc095816ca2; \
    python3 --version; \
    test "$(node --version)" = v22.20.0; \
    test "$(/opt/reference/bin/pastel format hex red)" = '#ff0000'; \
    test ! -e /root/.npm; \
    test ! -e /root/.cache; \
    test ! -e /tmp/node-compile-cache
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
