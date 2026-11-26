# Agent environment for dowithlogic/golang-clean-architecture-echo-to-gin (Harbor 0.24, Go profile). Harbor builds it because task.toml
# sets no [environment].docker_image. tests/Dockerfile repeats these stages plus the verifier tail;
# keep both in sync. The verifier tail needs python>=3.12 for harbor-rewardkit, so the `environment`
# stage is a python:3.12 base with the Go toolchain and an offline module cache copied in.

# Go toolchain, pinned. Only this stage has network (build time); the agent and verifier run offline.
FROM docker.io/library/golang:1.27-bookworm@sha256:5cf287a799e6b94384bad13d16b14904c531f51ba65792237e122ce42b392f61 AS gotoolchain

# Starting code: https://github.com/Zahgon/golang-clean-architecture at the task's base_commit. Only that commit is fetched and .git is dropped,
# so the reference commit and later history never reach the agent.
FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 AS source
# apt: exact versions from a dated Debian snapshot, so a rebuild resolves the same packages after the mirror moves on (QC-I3). The list is used for the install only; /etc/apt keeps its stock sources.
RUN printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261101T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261101T000000Z bookworm-updates main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261101T000000Z bookworm-security main' > /tmp/apt-snapshot.list \
    && APT='-o Dir::Etc::SourceList=/tmp/apt-snapshot.list -o Dir::Etc::SourceParts=/dev/null -o Acquire::Retries=5' \
    && apt-get $APT update \
    && apt-get $APT install -y --no-install-recommends ca-certificates=20250419~deb12u2 git=1:2.39.5-0+deb12u3 \
    && rm -rf /var/lib/apt/lists/* /tmp/apt-snapshot.list
ARG REPO=https://github.com/DoWithLogic/golang-clean-architecture.git
ARG COMMIT=c918cf10fed2c580906216e653d473cff1214da3
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git /src/.github

# Offline Go module cache: the base era's full module graph, plus (when the spec lists target_pins as
# module@version) the graph a migration reaches by adding those modules to the base go.mod with `go get`,
# and every requirement listed in the pinned modules' own go.mod files (an offline `go get` of a pin
# checks its imports at those versions). Removing the old stack afterwards only drops modules, so both
# eras build offline from this cache. The stage fails unless `go get <pins>` works offline on the base.
FROM gotoolchain AS gomod
ENV GOTOOLCHAIN=local GOFLAGS=-mod=mod CGO_ENABLED=0 GOMODCACHE=/out/gomod LANG=C.UTF-8 TZ=UTC
COPY --from=source /src/ /src/
RUN set -eux; \
    cd /src; \
    for attempt in 1 2 3 4 5 6; do go mod download all && break; [ "$attempt" = 6 ] && exit 1; sleep 10; done; \
    go mod verify; \
    set -- github.com/gin-gonic/gin@v1.12.0 go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin@v0.65.0; \
    if [ "$#" -gt 0 ]; then \
      cp -a /src /tmp/target; cd /tmp/target; \
      for attempt in 1 2 3 4 5 6; do go get "$@" && go mod download all && break; [ "$attempt" = 6 ] && exit 1; sleep 10; done; \
      for pin in "$@"; do \
        gomod="$(go mod download -json "$pin" | sed -n 's/^[[:space:]]*"GoMod": "\(.*\)",*$/\1/p')"; \
        for req in $(awk '/^require \(/{b=1;next} b&&/^\)/{b=0} b&&NF>=2&&$1!="//"{print $1"@"$2} /^require [^(]/{print $2"@"$3}' "$gomod"); do \
          for attempt in 1 2 3 4 5 6; do go mod download "$req" && break; [ "$attempt" = 6 ] && exit 1; sleep 10; done; \
        done; \
      done; \
      go mod verify; \
      cp -a /src /tmp/offline; cd /tmp/offline; GOPROXY=off go get "$@"; \
      cd /; rm -rf /tmp/target /tmp/offline; \
    fi; \
    rm -rf /out/gomod/cache/vcs

FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 AS environment
ENV DEBIAN_FRONTEND=noninteractive LANG=C.UTF-8 TZ=UTC \
    GOPATH=/home/go GOMODCACHE=/home/go/pkg/mod GOCACHE=/tmp/gocache \
    GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local CGO_ENABLED=0 \
    PATH=/usr/local/go/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
RUN printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261101T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261101T000000Z bookworm-updates main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261101T000000Z bookworm-security main' > /tmp/apt-snapshot.list \
    && APT='-o Dir::Etc::SourceList=/tmp/apt-snapshot.list -o Dir::Etc::SourceParts=/dev/null -o Acquire::Retries=5' \
    && apt-get $APT update \
    && apt-get $APT install -y --no-install-recommends git=1:2.39.5-0+deb12u3 curl=7.88.1-10+deb12u15 ca-certificates=20250419~deb12u2 bash=5.2.15-2+b13 procps=2:4.0.2-3 tmux=3.3a-3 build-essential=12.9 \
    && rm -rf /var/lib/apt/lists/* /tmp/apt-snapshot.list
COPY --from=gotoolchain /usr/local/go /usr/local/go
COPY --from=gomod /out/gomod/ /home/go/pkg/mod/
# uid 1000 (agent, grader) must be able to take the module cache's lock files offline (QC-23/QC-28)
RUN chmod -R a+rwX /home/go /home/go/pkg/mod
COPY --from=source /src/ /workspace/
# uid 1000 (agent, grader) edits the repository in place
RUN chmod -R a+rwX /workspace && find /workspace -type f \( -name '*.sh' -o -name 'entrypoint*' \) -exec chmod 755 {} +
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
