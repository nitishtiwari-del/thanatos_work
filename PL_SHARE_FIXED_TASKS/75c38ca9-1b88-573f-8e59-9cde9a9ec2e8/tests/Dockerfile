# Verifier image for the python-markdown2 Python to Go migration (Harbor 0.24 separate verifier); it bundles tests/ at
# /tests. Grading is differential: /opt/original is the base commit, run on the same Python 3.12 image as the agent's
# environment, and test_outputs.py --record converts the whole corpus of config.json with it while this image is built,
# keeping the results in /opt/grader/expected.json. The original, the recordings, /tests and the Python interpreter are
# open to root only; the delivered code, which runs as `grader` (uid 1000), can neither read nor execute them. The
# image also holds the Go 1.23.12 toolchain of the agent image, git, setpriv, pkill and RewardKit for offline use.
# The agent never runs here: Harbor uploads the agent's /workspace afterwards.
ARG BASE_SHA=a3716b5e0aeba16b6e85965b2e5019d174328f36
ARG BASE_TREE=1a67a9c7ccb893b26108a3d28248529402e94ddf
ARG CANONICAL_REPO_URL=https://github.com/trentm/python-markdown2

FROM --platform=$BUILDPLATFORM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS fetch
ARG BASE_SHA
ARG BASE_TREE
ARG CANONICAL_REPO_URL
SHELL ["/bin/sh", "-o", "pipefail", "-c"]
WORKDIR /src
RUN git init -q . \
 && git fetch --depth=1 --no-tags "$CANONICAL_REPO_URL" "$BASE_SHA" \
 && test "$(git rev-parse FETCH_HEAD)" = "$BASE_SHA" \
 && test "$(git rev-parse 'FETCH_HEAD^{tree}')" = "$BASE_TREE" \
 && mkdir -p /out/original \
 && git -c core.autocrlf=false archive --format=tar FETCH_HEAD | tar -xf - -C /out/original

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

FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1
RUN rm -f /etc/apt/sources.list.d/* \
 && printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261015T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261015T000000Z bookworm-security main' \
      > /etc/apt/sources.list \
 && apt-get update \
 && apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 git-man=1:2.39.5-0+deb12u3 procps=2:4.0.2-3 \
 && rm -rf /var/lib/apt/lists/* \
 && setpriv --version > /dev/null && pkill --version > /dev/null
COPY --from=toolchain /out/usr/local/go /usr/local/go
COPY --from=fetch /out/original/ /opt/original/
# Harbor RewardKit, pre-resolved so test.sh runs `uvx --offline` without PyPI access at grading time.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_CACHE_DIR=/opt/uv-cache UV_PYTHON_DOWNLOADS=never UV_PYTHON=python3 LITELLM_LOCAL_MODEL_COST_MAP=True
RUN uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null && chmod -R a+rX /opt/uv-cache
RUN useradd --uid 1000 --create-home --shell /bin/bash grader \
 && /usr/local/go/bin/go version \
 && find / -xdev -type f -perm /6000 -exec chmod a-s {} + \
 && mkdir /workspace
COPY . /tests/
# Record the original over the corpus, then close the original, the recordings, the tests and the interpreter to
# everyone but root.
RUN python3 -I /tests/test_outputs.py --record \
 && chmod -R go-rwx /opt/original /opt/grader \
 && chmod 700 /tests && chmod 755 /tests/test.sh \
 && chmod 750 /usr/local/bin/python3.12 \
 && test "$(setpriv --reuid 1000 --regid 1000 --clear-groups -- sh -c 'python3 -c 1 2>/dev/null || echo closed')" = closed \
 && test "$(setpriv --reuid 1000 --regid 1000 --clear-groups -- sh -c 'ls /opt/original >/dev/null 2>&1 || echo closed')" = closed
WORKDIR /tests
CMD ["/bin/bash"]
