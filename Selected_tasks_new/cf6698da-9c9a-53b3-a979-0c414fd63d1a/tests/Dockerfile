# Agent environment for kurz-infrastructure/demucs-go-port (Harbor 0.24). Harbor builds it because task.toml sets no
# [environment].docker_image. tests/Dockerfile repeats these stages; keep both in sync.
#
# Profile go: cross-stack LANGUAGE migration into Go. The starting code is the source-stack tree at
# base_commit; the agent writes the Go component. The Go toolchain is the digest-pinned base image and
# the build is offline (GOPROXY=off, GOFLAGS=-mod=mod, GOTOOLCHAIN=local), so the ported component must
# build from the standard library alone -- there is no module proxy and no module cache to fetch from.
# Every apt package is pinned to an exact version served by snapshot.debian.org at 20250915T000000Z, so
# RUN-time package resolution stays reproducible as the suite rolls forward (QC-I3). Python >= 3.12 is
# copied in from a digest-pinned image: harbor-rewardkit needs it in the verifier, and it keeps the
# source-stack interpreter available so the original program can still be read and run for comparison.

# Starting code: https://github.com/kurz-infrastructure/demucs at the task's base_commit. Only that commit is fetched and .git is dropped,
# and the Dockerfile asserts rev-parse HEAD == base_commit before dropping it, so the agent's workspace
# identity is verifiable (QC-C7/QC-I6) and the reference commit and later history never reach the agent.
FROM golang:1.27-bookworm@sha256:972b4110ba0f47539a975c31e52c64765e1ff19f2d74469ae4a595c6676e80a5 AS source
RUN set -eux; \
    printf 'deb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20250915T000000Z bookworm main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian-security/20250915T000000Z bookworm-security main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20250915T000000Z bookworm-updates main\n' > /etc/apt/sources.list; \
    rm -f /etc/apt/sources.list.d/*.list /etc/apt/sources.list.d/*.sources; \
    apt-get -o Acquire::Check-Valid-Until=false update; \
    apt-get install -y --no-install-recommends ca-certificates=20250419~deb12u2 git=1:2.39.5-0+deb12u3; \
    rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/kurz-infrastructure/demucs.git
ARG COMMIT=e976d93ecc3865e5757426930257e200846a520a
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git /src/.github

FROM golang:1.27-bookworm@sha256:972b4110ba0f47539a975c31e52c64765e1ff19f2d74469ae4a595c6676e80a5 AS environment
ENV DEBIAN_FRONTEND=noninteractive LANG=C.UTF-8 LC_ALL=C.UTF-8 \
    GOMODCACHE=/opt/gomodcache GOCACHE=/opt/go-build-cache \
    GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOFLAGS=-mod=mod CGO_ENABLED=0 \
    PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
RUN set -eux; \
    printf 'deb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20250915T000000Z bookworm main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian-security/20250915T000000Z bookworm-security main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20250915T000000Z bookworm-updates main\n' > /etc/apt/sources.list; \
    rm -f /etc/apt/sources.list.d/*.list /etc/apt/sources.list.d/*.sources; \
    apt-get -o Acquire::Check-Valid-Until=false update; \
    apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 \
        curl=7.88.1-10+deb12u15 ca-certificates=20250419~deb12u2 bash=5.2.15-2+b13 \
        procps=2:4.0.2-3 tmux=3.3a-3; \
    rm -rf /var/lib/apt/lists/*
# Python >= 3.12 on PATH (harbor-rewardkit in the verifier requires it, and it is the source stack of
# this migration), from a digest-pinned image. The Go toolchain lives under /usr/local/go, so
# overlaying Python's /usr/local does not clobber it.
COPY --from=python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 /usr/local/bin/ /usr/local/bin/
COPY --from=python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 /usr/local/lib/ /usr/local/lib/
RUN ldconfig && python3 --version && go version
# An empty but present module cache: the ported component is standard-library only, so there is
# nothing to prefetch, and GOPROXY=off makes any added third-party require fail to build.
RUN set -eux; mkdir -p /opt/gomodcache/cache/download /opt/go-build-cache; \
    chmod -R a+rwX /opt/gomodcache /opt/go-build-cache; \
    go env GOMODCACHE GOCACHE
COPY --from=source /src/ /workspace/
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
# Black-box test harness: an unprivileged account that builds and runs the submission's Go tests so
# the code under test cannot touch the grader, its venv or the hidden tests (all root-owned). The
# grader gets its own GOMODCACHE and an empty GOCACHE; grading compiles the submission offline
# (GOPROXY=off), so a ported component that needs a module proxy at grade time cannot score.
RUN set -eux; \
    useradd --create-home --uid 1500 --shell /bin/bash grader; \
    mkdir -p /opt/verifier-go/gocache /opt/verifier-go/home; \
    cp -a /opt/gomodcache /opt/verifier-go/modcache; \
    test -d /opt/verifier-go/modcache/cache/download; \
    chown -R grader:grader /opt/verifier-go
COPY . /tests/
RUN chmod 755 /tests/test.sh
