# Grader image for the signified Python to Rust migration.
# The source and cache stages are repeated verbatim from environment/Dockerfile
# and are built from public sources, not FROM the run image. Keep both in sync.

FROM rust:1.88-bookworm@sha256:af306cfa71d987911a781c37b59d7d67d934f49684058f96cf72079c3626bfe0 AS source
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates git \
    && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/dougmercer/signified
ARG COMMIT=9e1050a9ed4c0992a4e83dac95327d22895d9b55
RUN git init -q /src \
    && cd /src \
    && git remote add origin "$REPO" \
    && git fetch -q --depth 1 origin "$COMMIT" \
    && git checkout -q --detach FETCH_HEAD \
    && test "$(git rev-parse HEAD)" = "$COMMIT" \
    && rm -rf /src/.git

FROM rust:1.88-bookworm@sha256:af306cfa71d987911a781c37b59d7d67d934f49684058f96cf72079c3626bfe0 AS cache
ENV UV_CACHE_DIR=/opt/uv-cache \
    UV_PYTHON_INSTALL_DIR=/opt/uv-python \
    CARGO_HOME=/opt/cargo
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates git \
    && rm -rf /var/lib/apt/lists/*
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /usr/local/bin/
ARG REPO=https://github.com/dougmercer/signified
ARG COMMIT=9e1050a9ed4c0992a4e83dac95327d22895d9b55
ARG REFERENCE_COMMIT=22cccf1daeef935f74b9776648466ddfc78be8fc
# Warm one uv cache, one uv-managed Python 3.12 (bookworm ships 3.11) and one
# cargo registry for both the pure-Python uv_build base tree and the maturin
# plus pyo3 reference tree, test group included, so an offline `uv sync` and
# the maturin cargo build of either tree resolve without network.
RUN uv python install 3.12 \
    && git init -q /ref \
    && git -C /ref fetch -q --depth 1 "$REPO" "$REFERENCE_COMMIT" \
    && git -C /ref checkout -q --detach FETCH_HEAD \
    && test "$(git -C /ref rev-parse HEAD)" = "$REFERENCE_COMMIT" \
    && cd /ref \
    && cargo fetch --manifest-path rust/Cargo.toml \
    && uv sync --group test \
    && git init -q /base \
    && git -C /base fetch -q --depth 1 "$REPO" "$COMMIT" \
    && git -C /base checkout -q --detach FETCH_HEAD \
    && test "$(git -C /base rev-parse HEAD)" = "$COMMIT" \
    && cd /base \
    && uv sync --group test \
    && cd / \
    && rm -rf /ref /base

# The grader restores the reference-era tests from /opt/reference.
FROM rust:1.88-bookworm@sha256:af306cfa71d987911a781c37b59d7d67d934f49684058f96cf72079c3626bfe0 AS reference
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates git \
    && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/dougmercer/signified
ARG REFERENCE_COMMIT=22cccf1daeef935f74b9776648466ddfc78be8fc
RUN git init -q /ref \
    && cd /ref \
    && git fetch -q --depth 1 "$REPO" "$REFERENCE_COMMIT" \
    && git checkout -q --detach FETCH_HEAD \
    && test "$(git rev-parse HEAD)" = "$REFERENCE_COMMIT" \
    && rm -rf /ref/.git

FROM rust:1.88-bookworm@sha256:af306cfa71d987911a781c37b59d7d67d934f49684058f96cf72079c3626bfe0 AS final
ENV UV_CACHE_DIR=/opt/uv-cache \
    UV_PYTHON_INSTALL_DIR=/opt/uv-python \
    CARGO_HOME=/opt/cargo \
    CARGO_NET_OFFLINE=true
RUN apt-get update \
    && apt-get install -y --no-install-recommends python3 git bash procps ca-certificates \
    && rm -rf /var/lib/apt/lists/*
COPY --from=cache /usr/local/bin/uv /usr/local/bin/uvx /usr/local/bin/
COPY --from=cache /opt/uv-cache /opt/uv-cache
COPY --from=cache /opt/uv-python /opt/uv-python
COPY --from=cache /opt/cargo /opt/cargo
# Warm reward-kit into the same uv cache test.sh reads, then go offline.
RUN uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null \
    && chmod -R a+rX /opt/uv-cache /opt/uv-python /opt/cargo
ENV UV_OFFLINE=1 \
    UV_PYTHON_DOWNLOADS=never
COPY --from=source /src /opt/original
COPY --from=reference /ref /opt/reference
RUN rm -rf /workspace && mkdir -p /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
WORKDIR /tests
ENTRYPOINT []
CMD ["bash", "/tests/test.sh"]
