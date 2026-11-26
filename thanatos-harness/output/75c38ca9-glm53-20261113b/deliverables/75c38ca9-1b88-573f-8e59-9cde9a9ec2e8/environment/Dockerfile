# Agent image for the python-markdown2 Python to Go migration. The workspace is the base commit; the original library
# and command line stay runnable offline with the image's Python 3.12 (python3 /opt/original/lib/markdown2.py, or
# import markdown2 with /opt/original/lib on sys.path). The Go 1.23.12 toolchain builds and tests the port offline
# with the standard library only. The image user is root; the agent user is uid 1000.
ARG BASE_SHA=a3716b5e0aeba16b6e85965b2e5019d174328f36
ARG BASE_TREE=1a67a9c7ccb893b26108a3d28248529402e94ddf
ARG CANONICAL_REPO_URL=https://github.com/trentm/python-markdown2

FROM --platform=$BUILDPLATFORM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS fetch
ARG BASE_SHA
ARG BASE_TREE
ARG CANONICAL_REPO_URL
SHELL ["/bin/sh", "-o", "pipefail", "-c"]
WORKDIR /out/workspace
RUN git init -q . \
 && git remote add origin "$CANONICAL_REPO_URL" \
 && git -c core.autocrlf=false fetch --depth=1 --no-tags origin "$BASE_SHA" \
 && git -c core.autocrlf=false -c advice.detachedHead=false checkout -q --detach FETCH_HEAD \
 && test "$(git rev-parse HEAD)" = "$BASE_SHA" \
 && test "$(git rev-parse 'HEAD^{tree}')" = "$BASE_TREE" \
 && git remote remove origin \
 && git gc -q --prune=now \
 && test -z "$(git status --porcelain)" \
 && mkdir -p /out/original \
 && git archive --format=tar HEAD | tar -xf - -C /out/original

FROM --platform=$BUILDPLATFORM golang:1.23.12-bookworm@sha256:167053a2bb901972bf2c1611f8f52c44d5fe7e762e5cab213708d82c421614db AS toolchain
ARG TARGETOS
ARG TARGETARCH
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
WORKDIR /fetch
RUN case "${TARGETARCH}" in \
      amd64) GO_SHA256=d3847fef834e9db11bf64e3fb34db9c04db14e068eeb064f49af747010454f90 ;; \
      arm64) GO_SHA256=52ce172f96e21da53b1ae9079808560d49b02ac86cecfa457217597f9bc28ab3 ;; \
      *) echo "unsupported TARGETARCH ${TARGETARCH}" >&2; exit 1 ;; \
    esac \
 && curl -fsSL --retry 5 --retry-all-errors -o go.tar.gz "https://dl.google.com/go/go1.23.12.${TARGETOS}-${TARGETARCH}.tar.gz" \
 && printf '%s  %s\n' "${GO_SHA256}" go.tar.gz | sha256sum -c - \
 && mkdir -p /out/usr/local \
 && tar -C /out/usr/local -xzf go.tar.gz \
 && rm go.tar.gz

FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 AS runtime
ARG BASE_SHA
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
ENV DEBIAN_FRONTEND=noninteractive
RUN rm -f /etc/apt/sources.list.d/* \
 && printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261015T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261015T000000Z bookworm-security main' \
      > /etc/apt/sources.list \
 && apt-get update \
 && apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 git-man=1:2.39.5-0+deb12u3 procps=2:4.0.2-3 \
      tmux=3.3a-3 make=4.3-4.1 \
 && rm -rf /var/lib/apt/lists/* \
 && git --version && python3 --version
COPY --from=toolchain /out/usr/local/go /usr/local/go
# The original, unchanged and read-only, for probing after the workspace has been migrated.
COPY --from=fetch /out/original/ /opt/original/
RUN groupadd --gid 1000 agent \
 && useradd --uid 1000 --gid 1000 --create-home --home-dir /home/agent --shell /bin/bash agent \
 && chown -R root:root /opt/original \
 && chmod -R a+rX,a-w /opt/original \
 && find / -xdev -type f -perm /6000 -exec chmod a-s {} + \
 && rm -rf /tmp/* /var/tmp/*
COPY --from=fetch --chown=1000:1000 /out/workspace/ /workspace/
ENV PATH=/usr/local/go/bin:/home/agent/go/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
    GOPROXY=off \
    GOSUMDB=off \
    GOTOOLCHAIN=local \
    GOTELEMETRY=off \
    CGO_ENABLED=0 \
    PYTHONDONTWRITEBYTECODE=1
RUN git config --system --add safe.directory /workspace \
 && test "$(git -C /workspace rev-parse HEAD)" = "a3716b5e0aeba16b6e85965b2e5019d174328f36" \
 && test -z "$(git -C /workspace status --porcelain)" \
 && go version \
 && echo '*boo!*' | python3 /opt/original/lib/markdown2.py | grep -qx '<p><em>boo!</em></p>'
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
