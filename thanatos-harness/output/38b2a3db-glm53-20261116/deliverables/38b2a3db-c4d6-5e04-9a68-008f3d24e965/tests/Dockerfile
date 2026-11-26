# Agent environment for ethara/change-case-ts-to-rust (Harbor 0.24). Harbor builds it because task.toml sets no
# [environment].docker_image. tests/Dockerfile repeats these stages; keep both in sync.

# Starting code: https://github.com/Zahgon/change-case at the task's base_commit. Only that commit is fetched and .git is dropped,
# so the reference commit and later history never reach the agent. The rust slim image does not ship
# git, so we install it here just long enough to fetch the base commit.
FROM rust:1.88.0-slim-bookworm@sha256:38bc5a86d998772d4aec2348656ed21438d20fcdce2795b56ca434cf21430d89 AS source
ARG REPO=https://github.com/Zahgon/change-case.git
ARG COMMIT=9d5505c7e807544a18d98052802985069ac190d0
ENV DEBIAN_FRONTEND=noninteractive
RUN set -eux; \
    apt-get update; apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 ca-certificates=20250419~deb12u2; rm -rf /var/lib/apt/lists/*; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git /src/.github

# Offline Cargo registry+git cache for the starting code and for the migration target. The toolchain
# must be exactly the pinned one. Base Cargo.toml files (if any) are resolved with cargo fetch
# --locked against the committed Cargo.lock. The target crate pins are resolved from a generated seed
# project (its Cargo.toml declares every pinned crate with =version), so transitive crates are cached
# too; the seed has no Cargo.lock, so cargo fetch runs without --locked. The seed itself is not kept.
FROM rust:1.88.0-slim-bookworm@sha256:38bc5a86d998772d4aec2348656ed21438d20fcdce2795b56ca434cf21430d89 AS refsource
ARG REFCOMMIT=3361df1567beafdcfdc1dbe33e5dd25c58a3a7f7
ENV DEBIAN_FRONTEND=noninteractive
RUN set -eux; \
    apt-get update; apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 ca-certificates=20250419~deb12u2; rm -rf /var/lib/apt/lists/*; \
    git init -q /refsrc; \
    git -C /refsrc fetch -q --depth 1 https://github.com/Zahgon/change-case.git "$REFCOMMIT"; \
    git -C /refsrc checkout -q --detach FETCH_HEAD; \
    rm -rf /refsrc/.git /refsrc/.github

FROM rust:1.88.0-slim-bookworm@sha256:38bc5a86d998772d4aec2348656ed21438d20fcdce2795b56ca434cf21430d89 AS cargocache
ENV CARGO_HOME=/usr/local/cargo RUSTUP_HOME=/usr/local/rustup
COPY --from=source /src/ /src/
COPY --from=refsource /refsrc/ /refsrc/
RUN set -eux; \
    test "$(rustc --version | awk '{print $2}')" = "1.88.0"; \
    mkdir -p "$CARGO_HOME"; \
    (cd /refsrc && cargo fetch --locked); \
    rm -rf /refsrc; \
    rm -rf "$CARGO_HOME/registry/src"

FROM rust:1.88.0-slim-bookworm@sha256:38bc5a86d998772d4aec2348656ed21438d20fcdce2795b56ca434cf21430d89 AS environment
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 \
    CARGO_HOME=/usr/local/cargo RUSTUP_HOME=/usr/local/rustup \
    CARGO_NET_OFFLINE=true CARGO_TERM_COLOR=never
RUN apt-get update && apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 curl=7.88.1-10+deb12u15 ca-certificates=20250419~deb12u2 bash=5.2.15-2+b13 procps=2:4.0.2-3 tmux=3.3a-3 libexpat1=2.5.0-1+deb12u5 libsqlite3-0=3.40.1-2+deb12u2 && rm -rf /var/lib/apt/lists/*
# CPython for the verifier's harbor-rewardkit (needs >= 3.12; the rust slim image's Debian ships 3.11).
# libexpat1 and libsqlite3-0 above are the shared libs the copied CPython links against.
COPY --from=public.ecr.aws/docker/library/python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 /usr/local/ /usr/local/
RUN ldconfig && python3 -c 'import sys, ssl, sqlite3, venv; assert sys.version_info >= (3, 12), sys.version'
COPY --from=cargocache /usr/local/cargo/ /usr/local/cargo/
# Non-root agents (uid 1000) must be able to write the cargo cache and target dirs.
RUN chmod -R a+rwX /usr/local/cargo
COPY --from=source /src/ /workspace/
RUN set -eux; test "$(rustc --version | awk '{print $2}')" = "1.88.0"
RUN find /workspace -type f \( -name '*.sh' -o -name 'entrypoint*' \) -exec chmod 755 {} +
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]

FROM environment
# Harbor RewardKit in its own venv: exact pin, full dependency closure hash-locked at build time, so
# test.sh runs it with no PyPI access while grading.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_PYTHON_DOWNLOADS=never LITELLM_LOCAL_MODEL_COST_MAP=True
RUN set -eux; mkdir -p /opt/rewardkit; echo 'harbor-rewardkit==0.2.3' | uv pip compile --no-cache --python python3 --generate-hashes - -o /opt/rewardkit/requirements.lock; uv venv --python python3 /opt/rewardkit/venv; uv pip install --no-cache --python /opt/rewardkit/venv/bin/python --require-hashes -r /opt/rewardkit/requirements.lock; /opt/rewardkit/venv/bin/rewardkit --help >/dev/null
# The original (starting) code for the judge's before/after diff. /workspace is emptied: the delivery
# is uploaded there, and a missing upload must grade as an empty delivery, never as the original code.
RUN cp -a /workspace /opt/original && rm -rf /workspace && mkdir /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
