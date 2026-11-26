# Agent environment for zahgon/awesome-artificial-intelligence-python-to-rust (Harbor 0.24, rust profile). Harbor builds it because task.toml
# sets no [environment].docker_image. tests/Dockerfile repeats these stages; keep both in sync.

# Starting code: https://github.com/Zahgon/awesome-artificial-intelligence__ at the task's base_commit. Only that commit is fetched and .git is dropped,
# so the reference commit and later history never reach the agent.
FROM rust:1-slim-bookworm@sha256:86234e857a413004348b471d11a4ebe1aa92d2eae2b6b143cac68fd1ac3c48be AS source
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/Zahgon/awesome-artificial-intelligence__.git
ARG COMMIT=ab1c3cceef8ab906586505a7a7a293f434280862
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git /src/.github

# Offline cargo registry cache for the starting dependencies and for the migration target. Build-time
# network only; the agent and verifier run fully offline against CARGO_HOME (/opt/cargo). Base and
# target are fetched separately so both dependency trees are present in the cache.
FROM rust:1-slim-bookworm@sha256:86234e857a413004348b471d11a4ebe1aa92d2eae2b6b143cac68fd1ac3c48be AS cache
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git && rm -rf /var/lib/apt/lists/*
ENV CARGO_HOME=/opt/cargo
# Target dependencies resolved from the reference commit (its Cargo.lock if present). Toolchain pin
# files only select a compiler (and may name a machine-local path), so they are dropped before fetching
# with the image's toolchain.
ARG REPO=https://github.com/Zahgon/awesome-artificial-intelligence__.git
ARG REF=ed349c39a0d5da9e27276edcd41ca37ef80a662f
RUN set -eux; \
    git init -q /ref; \
    git -C /ref fetch -q --depth 1 "$REPO" "$REF"; \
    git -C /ref checkout -q --detach FETCH_HEAD; \
    cd /ref; \
    rm -f rust-toolchain rust-toolchain.toml; \
    if [ -f Cargo.toml ]; then cargo fetch --locked || cargo fetch; fi
# Starting (base-commit) dependencies, when the base era is already a cargo project.
COPY --from=source /src/ /base/
RUN set -eux; cd /base; if [ -f Cargo.toml ]; then cargo fetch; fi

FROM rust:1-slim-bookworm@sha256:86234e857a413004348b471d11a4ebe1aa92d2eae2b6b143cac68fd1ac3c48be AS environment
ENV DEBIAN_FRONTEND=noninteractive \
    CARGO_HOME=/opt/cargo CARGO_NET_OFFLINE=true
RUN apt-get update && apt-get install -y --no-install-recommends git curl ca-certificates bash procps tmux python3 && rm -rf /var/lib/apt/lists/*
COPY --from=cache /opt/cargo/ /opt/cargo/
# Required: the agent runs as uid 1000, and cargo falls back to $HOME/.cargo whenever
# CARGO_HOME is unset, so the cache must be writable and reachable by both paths.
RUN chmod -R a+rwX /opt/cargo \
 && mkdir -p /home/agent \
 && ln -sfn /opt/cargo /home/agent/.cargo \
 && chown 1000:1000 /home/agent \
 && chown -h 1000:1000 /home/agent/.cargo
COPY --from=source /src/ /workspace/
RUN find /workspace -type f \( -name '*.sh' -o -name 'entrypoint*' \) -exec chmod 755 {} +
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
