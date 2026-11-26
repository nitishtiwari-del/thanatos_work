# Agent environment for zahgon/temporal-polyfill-ts-to-go (Harbor 0.24). Harbor builds it because task.toml sets no
# [environment].docker_image. tests/Dockerfile repeats these stages; keep both in sync.

# Starting code: https://github.com/Zahgon/temporal-polyfill at the task's base_commit. Only that commit is fetched and .git is dropped,
# so the reference commit and later history never reach the agent.
FROM docker.io/library/golang:1.27-bookworm@sha256:972b4110ba0f47539a975c31e52c64765e1ff19f2d74469ae4a595c6676e80a5 AS source
ARG REPO=https://github.com/Zahgon/temporal-polyfill.git
ARG COMMIT=c55b211de913320d8aba32c456bb45914739f414
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git 

# The original, built from source at the base commit with its own lockfile: the reference the
# agent may run to observe the behaviour to reproduce.
FROM docker.io/library/node:24-bookworm@sha256:6449e19d8184d84062525b6a7524def03146c2cb04a7f08b076680d0e8e4240a AS original
COPY --from=source /src/ /opt/original/
RUN set -eux; cd /opt/original; npm ci --ignore-scripts --no-audit --no-fund; npm run build; rm -rf node_modules tsc-out; npm ci --omit=dev --ignore-scripts --no-audit --no-fund; rm -f dist/*.map dist/index.umd.js; rm -rf /root/.npm

# Offline Go module cache holding the migration target's closure, pinned by its go.sum.
FROM docker.io/library/golang:1.27-bookworm@sha256:972b4110ba0f47539a975c31e52c64765e1ff19f2d74469ae4a595c6676e80a5 AS modcache
COPY <<'GOMOD' /closure/go.mod
module github.com/js-temporal/temporal-polyfill-go

go 1.27
GOMOD
COPY <<'GOSUM' /closure/go.sum

GOSUM
RUN set -eux; cd /closure; printf 'package main\n\nfunc main() {}\n' > main.go; \
    mkdir -p /opt/gomodcache; GOMODCACHE=/opt/gomodcache GOFLAGS=-mod=mod go mod download all; chmod -R a+rX /opt/gomodcache

FROM docker.io/library/golang:1.27-bookworm@sha256:972b4110ba0f47539a975c31e52c64765e1ff19f2d74469ae4a595c6676e80a5 AS environment
ENV DEBIAN_FRONTEND=noninteractive

# Node runs only the reference original; the delivery is a Go library.
COPY --from=original /usr/local/bin/node /usr/local/bin/node
COPY --from=original /opt/original/ /opt/original/
COPY --from=modcache /opt/gomodcache/ /opt/gomodcache/
# The agent runs as uid 1000, and go writes into the module cache.
RUN chmod -R a+rwX /opt/gomodcache
ENV GOMODCACHE=/opt/gomodcache \
    GOFLAGS=-mod=mod \
    GOPROXY=off \
    GOSUMDB=off \
    GOTOOLCHAIN=local \
    CGO_ENABLED=0
COPY --from=source /src/ /workspace/
# harbor-rewardkit needs Python >= 3.12 and the Go images ship 3.11, so a uv-managed interpreter
# becomes the default python3.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_PYTHON_INSTALL_DIR=/opt/uv-python
RUN set -eux; \
    uv python install 3.12; \
    ln -sf "$(ls -d /opt/uv-python/*/bin/python3 | head -1)" /usr/local/bin/python3; \
    python3 --version; node --version
# A login shell rebuilds PATH from /etc/profile and would drop the Go directory.
RUN printf '%s\n' 'PATH=/usr/local/go/bin:/usr/local/bin:$PATH' > /etc/profile.d/toolchains.sh
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]

FROM environment
# The grader runs no JavaScript: no installed original and no Node.js in the grading image.
RUN rm -rf /opt/original /usr/local/bin/node
# Harbor RewardKit in its own venv: exact pin, full dependency closure hash-locked at build time, so
# test.sh runs it with no PyPI access while grading.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
# uv defaults to a 30s per-download timeout. Resolving rewardkit pulls ~100 wheels including
# litellm and botocore, so on a slow or busy network a single slow wheel fails the whole build;
# the retry loop makes that transient rather than fatal.
ENV UV_PYTHON_DOWNLOADS=never LITELLM_LOCAL_MODEL_COST_MAP=True UV_HTTP_TIMEOUT=300
RUN set -eux; mkdir -p /opt/rewardkit; echo 'harbor-rewardkit==0.2.3' | uv pip compile --no-cache --python python3 --generate-hashes - -o /opt/rewardkit/requirements.lock; uv venv --python python3 /opt/rewardkit/venv; for attempt in 1 2 3; do uv pip install --no-cache --python /opt/rewardkit/venv/bin/python --require-hashes -r /opt/rewardkit/requirements.lock && break; [ "$attempt" = 3 ] && exit 1; sleep 5; done; /opt/rewardkit/venv/bin/rewardkit --help >/dev/null
# The original (starting) code for the judge's before/after diff. /workspace is emptied: the delivery
# is uploaded there, and a missing upload must grade as an empty delivery, never as the original code.
RUN cp -a /workspace /opt/original && rm -rf /workspace && mkdir /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
