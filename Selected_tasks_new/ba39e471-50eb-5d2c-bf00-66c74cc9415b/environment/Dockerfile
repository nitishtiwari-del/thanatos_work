# Agent run image for the signified Python to Rust migration.
# Every FROM and COPY --from image is pinned to a multi-arch index digest.
# tests/Dockerfile repeats the source and cache stages; keep both in sync.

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

FROM rust:1.88-bookworm@sha256:af306cfa71d987911a781c37b59d7d67d934f49684058f96cf72079c3626bfe0 AS final
ENV UV_CACHE_DIR=/opt/uv-cache \
    UV_PYTHON_INSTALL_DIR=/opt/uv-python \
    UV_PYTHON_DOWNLOADS=never \
    UV_OFFLINE=1 \
    CARGO_HOME=/opt/cargo \
    CARGO_NET_OFFLINE=true
RUN apt-get update \
    && apt-get install -y --no-install-recommends python3 git bash procps ca-certificates \
    && rm -rf /var/lib/apt/lists/*
COPY --from=cache /usr/local/bin/uv /usr/local/bin/uvx /usr/local/bin/
COPY --from=cache --chown=1000:0 /opt/uv-cache /opt/uv-cache
COPY --from=cache --chown=1000:0 /opt/uv-python /opt/uv-python
COPY --from=cache --chown=1000:0 /opt/cargo /opt/cargo
COPY --from=source /src /workspace
RUN chown -R 1000:0 /opt/uv-cache /opt/uv-python /opt/cargo /workspace \
    && chmod -R u+rwX,g+rwX /opt/uv-cache /opt/uv-python /opt/cargo /workspace \
    && find /workspace -name '*.sh' -exec chmod 755 {} +
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
