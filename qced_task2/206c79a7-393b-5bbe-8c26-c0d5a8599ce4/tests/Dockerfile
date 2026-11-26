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
COPY --from=source /src/ /workspace/
RUN find /workspace -type f \( -name '*.sh' -o -name 'entrypoint*' \) -exec chmod 755 {} +
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]

FROM environment
# Harbor RewardKit in its own venv: exact pin, full dependency closure hash-locked at build time, so
# test.sh runs it with no PyPI access while grading.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_PYTHON_DOWNLOADS=automatic LITELLM_LOCAL_MODEL_COST_MAP=True
RUN set -eux; mkdir -p /opt/rewardkit; echo 'harbor-rewardkit==0.2.3' | uv pip compile --no-cache --python 3.12 --generate-hashes - -o /opt/rewardkit/requirements.lock; uv venv --python 3.12 /opt/rewardkit/venv; uv pip install --no-cache --python /opt/rewardkit/venv/bin/python --require-hashes -r /opt/rewardkit/requirements.lock; /opt/rewardkit/venv/bin/rewardkit --help >/dev/null
# The original (starting) code for the judge's before/after diff. /workspace is emptied: the delivery
# is uploaded there, and a missing upload must grade as an empty delivery, never as the original code.
RUN cp -a /workspace /opt/original && rm -rf /workspace && mkdir /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
