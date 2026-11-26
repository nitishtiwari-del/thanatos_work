# Agent environment for zahgon/docker-ddns-server-echo-to-gin (Harbor 0.24). Harbor builds it because task.toml sets no
# [environment].docker_image. tests/Dockerfile repeats these stages; keep both in sync.

# Starting code: https://github.com/Zahgon/docker-ddns-server at the task's base_commit. Only that commit is fetched and .git is dropped,
# so the reference commit and later history never reach the agent.
FROM golang:1.22-bookworm@sha256:3d699e4d15d0f8f13c9195c0632a16702b8cbdece2955af1c23b37ae5d55a253 AS source
# Package versions are pinned so a rebuild resolves the same packages the digest-pinned base shipped
# with; a version that has rotated off the mirror fails the build loudly instead of drifting silently.
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates=20250419~deb12u2 \
      git=1:2.39.5-0+deb12u3 \
    && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/Zahgon/docker-ddns-server.git
ARG COMMIT=6cc20a66e51f1782a9c392488458738099f5f94f
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git /src/.github
# Monorepo support (spec `repo_subdir` = "dyndns"): the Go module lives in a subdirectory, so the
# workspace root stays the repository root (keeping the gold diff paths valid) and only the dependency
# warming below descends into dyndns/.
RUN set -eux; test -f /src/dyndns/go.mod; test -f /src/dyndns/go.sum

# Offline module cache. The Go module graph is resolved ONCE here, at image build time, for the union
# of the starting dependencies (the base commit's dyndns/go.mod + go.sum, downloaded with
# `go mod download all` so the Echo stack is exact) and the migration target pins (resolved in a
# separate scratch module, because the two graphs disagree about several shared indirect versions and
# a single resolution would silently downgrade one of them). Both stacks therefore come from one
# prebuilt cache, so neither the agent nor the verifier needs a module proxy, and cgo-heavy packages
# such as mattn/go-sqlite3 are compiled once into the shared build cache instead of on every run.
FROM golang:1.22-bookworm@sha256:3d699e4d15d0f8f13c9195c0632a16702b8cbdece2955af1c23b37ae5d55a253 AS deps
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates=20250419~deb12u2 \
      git=1:2.39.5-0+deb12u3 \
      python3=3.11.2-1+b1 \
    && rm -rf /var/lib/apt/lists/*
ENV GOPATH=/opt/go GOMODCACHE=/opt/gomodcache GOCACHE=/opt/gocache GOFLAGS=-mod=mod CGO_ENABLED=1
COPY --from=source /src/dyndns/go.mod /src/dyndns/go.sum /opt/warm-base/
RUN set -eux; cd /opt/warm-base; go mod download all
# The migrated module requires these exact versions; they are the ones instruction.md publishes.
ARG TARGET_PINS="github.com/gin-gonic/gin@v1.10.1 \
github.com/bytedance/sonic@v1.11.6 \
github.com/bytedance/sonic/loader@v0.1.1 \
github.com/cloudwego/base64x@v0.1.4 \
github.com/cloudwego/iasm@v0.2.0 \
github.com/gin-contrib/sse@v0.1.0 \
github.com/goccy/go-json@v0.10.2 \
github.com/json-iterator/go@v1.1.12 \
github.com/klauspost/cpuid/v2@v2.2.7 \
github.com/modern-go/concurrent@v0.0.0-20180306012644-bacd9c7ef1dd \
github.com/modern-go/reflect2@v1.0.2 \
github.com/pelletier/go-toml/v2@v2.2.2 \
github.com/twitchyliquid64/golang-asm@v0.15.1 \
github.com/ugorji/go/codec@v1.3.2 \
golang.org/x/arch@v0.8.0 \
golang.org/x/crypto@v0.23.0 \
golang.org/x/net@v0.25.0 \
golang.org/x/sys@v0.20.0 \
golang.org/x/text@v0.15.0 \
google.golang.org/protobuf@v1.34.1 \
gopkg.in/yaml.v3@v3.0.1"
RUN set -eux; \
    mkdir -p /opt/warm-target; \
    cd /opt/warm-target; \
    go mod init verifier/target; \
    go get $TARGET_PINS; \
    go mod download all
# Warm the shared build cache for both stacks: the starting module as it is, and a throwaway program
# that pulls in gin together with the goview gin adapter the migration needs.
COPY --from=source /src/dyndns/ /opt/warm-build/
RUN set -eux; cd /opt/warm-build; go build ./...
RUN set -eux; \
    cd /opt/warm-target; \
    printf '%s\n' \
      'package main' \
      '' \
      'import (' \
      '	"github.com/foolin/goview"' \
      '	"github.com/foolin/goview/supports/ginview"' \
      '	"github.com/gin-gonic/gin"' \
      ')' \
      '' \
      'func main() {' \
      '	engine := gin.New()' \
      '	engine.HTMLRender = ginview.New(goview.Config{Root: "views"})' \
      '	_ = engine' \
      '}' > /opt/warm-target/main.go; \
    go get github.com/foolin/goview@v0.3.0; \
    go build ./...; \
    rm -rf /opt/warm-build /opt/warm-target

# The hidden behaviour suite is driven from Python, so the image also carries a locked interpreter.
# uv is used instead of pip because the Debian python3 in the golang images ships without ensurepip.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_PYTHON_DOWNLOADS=never
RUN set -eux; uv venv --python python3 /opt/pytest-venv; \
    uv pip install --no-cache --python /opt/pytest-venv/bin/python pytest==8.4.2; \
    /opt/pytest-venv/bin/python -m pytest --version

FROM golang:1.22-bookworm@sha256:3d699e4d15d0f8f13c9195c0632a16702b8cbdece2955af1c23b37ae5d55a253 AS environment
# CGO stays enabled: gorm.io/driver/sqlite is backed by mattn/go-sqlite3, which is a cgo package, so
# the server and its tests do not build or run without a C toolchain. GOPROXY is off and GOSUMDB is
# off so every module resolution is served by the image-owned cache below and never by the network.
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 \
    CGO_ENABLED=1 GOFLAGS=-mod=mod GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local \
    GOPATH=/opt/go GOMODCACHE=/opt/gomodcache GOCACHE=/opt/gocache
RUN apt-get update && apt-get install -y --no-install-recommends bash=5.2.15-2+b13 \
      ca-certificates=20250419~deb12u2 \
      curl=7.88.1-10+deb12u15 \
      git=1:2.39.5-0+deb12u3 \
      procps=2:4.0.2-3 \
      python3=3.11.2-1+b1 \
      tmux=3.3a-3 \
    && rm -rf /var/lib/apt/lists/*
COPY --from=deps /opt/gomodcache/ /opt/gomodcache/
COPY --from=deps /opt/gocache/ /opt/gocache/
COPY --from=deps /opt/pytest-venv/ /opt/pytest-venv/
COPY --from=source /src/ /workspace/
# The module and build caches are image-owned, so a submission cannot shadow a dependency; they are
# only made writable so `go build` and `go test` can add their own compiled output.
RUN set -eux; mkdir -p /opt/go; chmod -R a+rwX /opt/gomodcache /opt/gocache /opt/go
RUN find /workspace -type f \( -name '*.sh' -o -name 'entrypoint*' \) -exec chmod 755 {} +
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]

FROM environment
# Harbor RewardKit in its own venv: exact pin, full dependency closure hash-locked at build time, so
# test.sh runs it with no PyPI access while grading.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV LITELLM_LOCAL_MODEL_COST_MAP=True UV_PYTHON_INSTALL_DIR=/opt/uv-python
# harbor-rewardkit needs Python >= 3.12; the Debian bookworm the Go toolchain image is built on ships
# 3.11, so uv materialises its own 3.12 under /opt, readable by any uid. The interpreter is baked into
# the image, so grading itself still runs with no network and no PyPI access.
RUN set -eux; mkdir -p /opt/rewardkit; for attempt in 1 2 3 4 5; do UV_PYTHON_DOWNLOADS=automatic uv python install 3.12 && break || sleep 10; done; chmod -R a+rX /opt/uv-python; echo 'harbor-rewardkit==0.2.3' | UV_PYTHON_DOWNLOADS=never uv pip compile --no-cache --python 3.12 --generate-hashes - -o /opt/rewardkit/requirements.lock; UV_PYTHON_DOWNLOADS=never uv venv --python 3.12 /opt/rewardkit/venv; uv pip install --no-cache --python /opt/rewardkit/venv/bin/python --require-hashes -r /opt/rewardkit/requirements.lock; chmod -R a+rX /opt/rewardkit; /opt/rewardkit/venv/bin/rewardkit --help >/dev/null
# The original (starting) code for the judge's before/after diff. /workspace is emptied: the delivery
# is uploaded there, and a missing upload must grade as an empty delivery, never as the original code.
RUN cp -a /workspace /opt/original && rm -rf /workspace && mkdir /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
