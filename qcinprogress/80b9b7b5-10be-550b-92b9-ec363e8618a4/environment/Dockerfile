# Agent environment for zahgon/pyyaml-python-to-go (Harbor 0.24). Harbor builds it because task.toml sets no
# [environment].docker_image. tests/Dockerfile repeats these stages; keep both in sync.

# Starting code: https://github.com/Zahgon/pyyaml- at the task's base_commit. Only that commit is fetched and .git is dropped,
# so the reference commit and later history never reach the agent.
FROM docker.io/library/golang:1.27-bookworm@sha256:972b4110ba0f47539a975c31e52c64765e1ff19f2d74469ae4a595c6676e80a5 AS source
ARG REPO=https://github.com/Zahgon/pyyaml-.git
ARG COMMIT=f5e4504a92f169f65350a1047dccb23bc97028be
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git 

# Offline Go module cache holding the migration target's closure, pinned by its go.sum.
FROM docker.io/library/golang:1.27-bookworm@sha256:972b4110ba0f47539a975c31e52c64765e1ff19f2d74469ae4a595c6676e80a5 AS modcache
COPY <<'GOMOD' /closure/go.mod
module github.com/yaml/pyyaml-go

go 1.27
GOMOD
COPY <<'GOSUM' /closure/go.sum

GOSUM
RUN set -eux; cd /closure; printf 'package main\n\nfunc main() {}\n' > main.go; \
    mkdir -p /opt/gomodcache; GOMODCACHE=/opt/gomodcache GOFLAGS=-mod=mod go mod download all; chmod -R a+rX /opt/gomodcache

FROM docker.io/library/golang:1.27-bookworm@sha256:972b4110ba0f47539a975c31e52c64765e1ff19f2d74469ae4a595c6676e80a5 AS environment
ENV DEBIAN_FRONTEND=noninteractive

# No JavaScript runtime and no built original: the original cannot be run here, and its
# source in /workspace is the specification. The floor was recorded at authoring time.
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
    python3 --version
# A login shell rebuilds PATH from /etc/profile and would drop the Go directory.
RUN printf '%s\n' 'PATH=/usr/local/go/bin:/usr/local/bin:$PATH' > /etc/profile.d/toolchains.sh
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
