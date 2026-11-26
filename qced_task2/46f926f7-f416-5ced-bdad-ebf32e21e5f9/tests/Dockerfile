# syntax=docker/dockerfile:1
# Environment for zahgon/pylatexenc-python-to-go: reimplementing a Python package as Go packages.
#
# The image carries the original Python tree as the reference to port from, the Go
# toolchain to port to, and a pre-populated module cache so the delivered packages
# build and test with no network at all. The delivery is additive: the Python tree
# stays as the reference, so the interpreter is here for the agent to read and run
# rather than as a graded artefact.
FROM docker.io/library/python:3.12-bookworm@sha256:14a4933e6cef421424f7a66d89a3f4eafcbd0d90e0a822251f298e05132dc735 AS source
ARG SOURCE_DATE_EPOCH
RUN apt-get update \
 && apt-get install -y --no-install-recommends git ca-certificates \
 && rm -rf /var/lib/apt/lists/*
WORKDIR /src
# The checkout is asserted, not assumed: a silently different tree would make the
# recorded floor describe code the agent never saw.
RUN git init -q . \
 && git remote add origin https://github.com/Zahgon/pylatexenc.git \
 && git fetch -q --depth 1 origin 0e936a10f125bc3357b1a9d68de0beec5f835a3f \
 && git checkout -q FETCH_HEAD \
 && test "$(git rev-parse HEAD)" = "0e936a10f125bc3357b1a9d68de0beec5f835a3f" \
 && rm -rf .git

FROM docker.io/library/golang:1.27-bookworm@sha256:972b4110ba0f47539a975c31e52c64765e1ff19f2d74469ae4a595c6676e80a5 AS modcache
ARG SOURCE_DATE_EPOCH
WORKDIR /closure
# The manifest and checksum file are the delivered module's own, so the warmed cache
# holds exactly the versions it resolves and nothing else. `go mod download all` walks
# the whole module graph rather than only the build list, which is what makes the test
# dependencies available offline too -- warming just the build list leaves `go test`
# reaching for the network on the first run.
COPY <<'GOMOD' /closure/go.mod
module github.com/phfaist/pylatexenc

go 1.27
GOMOD
COPY <<'GOSUM' /closure/go.sum

GOSUM
ENV GOMODCACHE=/opt/gomodcache
# A standard-library-only module downloads nothing, so the cache directory is created
# up front: the environment stage copies it either way.
RUN mkdir -p /opt/gomodcache && go mod download all && go mod download

FROM docker.io/library/python:3.12-bookworm@sha256:14a4933e6cef421424f7a66d89a3f4eafcbd0d90e0a822251f298e05132dc735 AS environment
ARG SOURCE_DATE_EPOCH
LABEL org.opencontainers.image.title="zahgon/pylatexenc-python-to-go"
LABEL org.opencontainers.image.source="https://github.com/Zahgon/pylatexenc"

# A shell, a process table and a multiplexer for the agent to work in; git lets it
# inspect its own diff. Versions are left to the base image's archive snapshot.
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      git curl ca-certificates bash procps tmux  \
 && rm -rf /var/lib/apt/lists/*

COPY --from=docker.io/library/golang:1.27-bookworm@sha256:972b4110ba0f47539a975c31e52c64765e1ff19f2d74469ae4a595c6676e80a5 /usr/local/go /usr/local/go
ENV GOROOT=/usr/local/go \
    GOPATH=/opt/go \
    GOMODCACHE=/opt/gomodcache \
    GOCACHE=/opt/gobuild \
    GOFLAGS=-mod=mod \
    GOPROXY=off \
    GOTOOLCHAIN=local \
    CGO_ENABLED=0 \
    PYTHONDONTWRITEBYTECODE=1
ENV PATH=/usr/local/go/bin:$PATH
# /etc/profile rebuilds PATH from scratch, so a login shell -- which is what an agent
# opening a terminal usually gets -- loses the ENV above and cannot find `go` at all.
# The Go environment variables survive, because only PATH is rewritten.
RUN printf 'export PATH=/usr/local/go/bin:$PATH\n' > /etc/profile.d/go-toolchain.sh

COPY --from=modcache /opt/gomodcache /opt/gomodcache

# GOPROXY=off makes every resolution come from the warmed cache, so prove that now
# rather than discovering a gap inside a sealed grading container. The probe module
# shares the delivered module's path so it resolves the same requirements.
RUN mkdir -p /tmp/offline/internal/check
COPY <<'GOMOD' /tmp/offline/go.mod
module github.com/phfaist/pylatexenc

go 1.27
GOMOD
COPY <<'GOSUM' /tmp/offline/go.sum

GOSUM
RUN printf 'package check\n\nimport (\n\t_ "fmt"\n\t_ "regexp"\n\t_ "sort"\n\t_ "strconv"\n\t_ "strings"\n\t_ "sync"\n\t_ "time"\n\t_ "unicode"\n\t_ "unicode/utf8"\n)\n' \
      > /tmp/offline/internal/check/check.go \
 && cd /tmp/offline && go build ./... && go vet ./... \
 && rm -rf /tmp/offline

# The agent and the grader both compile here, so the cache and build directories have
# to be writable by whichever uid the runtime picks. Keep this after every `go` command
# that runs as root: each one adds root-owned 0755 directories under GOCACHE.
RUN mkdir -p /opt/go /opt/gobuild && chmod -R 0777 /opt/gomodcache /opt/go /opt/gobuild

# Enough of the original package's dependency set that the agent can import and run the
# modules it is porting. The full requirements file is not installed: it pulls backends
# that need network credentials and a Windows-only Tk binding with no Linux wheel.
RUN python3 -m pip install --no-cache-dir --root-user-action=ignore pytest==8.4.2 iniconfig==2.1.0 packaging==25.0 pluggy==1.6.0 pygments==2.19.2
# The original, outside the repository the agent rewrites, to run while porting.
COPY --from=source /src/pylatexenc /opt/pylatexenc/pylatexenc
RUN cd / && PYTHONPATH=/opt/pylatexenc python3 -c 'from pylatexenc.latex2text import LatexNodes2Text; print(LatexNodes2Text().latex_to_text(r"\textbf{caf\"e} \ss{} $\alpha$"))'
# The original's own suite passes against that copy under the pinned pytest. The tests stay
# in the repository, so they are mounted for this check rather than copied into the image;
# the mount is writable because one test writes a scratch file beside itself, and what it
# writes is discarded with the mount.
RUN --mount=type=bind,from=source,source=/src/test,target=/tmp/plx-test,rw cd /tmp && PYTHONPATH=/opt/pylatexenc python3 -m pytest -q -p no:cacheprovider /tmp/plx-test

# harbor-rewardkit needs Python 3.12 or newer, and the verifier tail builds its venv with
# `uv venv --python python3`, so the base image's *own* python3 must already satisfy that.
# This profile's base is a Python image by construction, so assert it rather than install a
# second interpreter: too old a base is a spec error to fix in spec.json, not something to
# paper over here.
RUN python3 -c 'import sys; assert sys.version_info >= (3, 12), sys.version; print(sys.version)'

COPY --from=source /src/ /workspace/
WORKDIR /workspace

FROM environment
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
