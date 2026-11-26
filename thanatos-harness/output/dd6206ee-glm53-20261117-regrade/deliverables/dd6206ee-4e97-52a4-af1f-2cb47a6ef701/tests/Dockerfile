# Verifier image for the dev-mcp-servers TypeScript to Go migration (Harbor 0.24 separate verifier); it bundles tests/
# at /tests. Grading is differential: /opt/original holds the original monorepo at the base commit built with its own
# lockfile (the ten original servers and the npm dependencies of the original server.json checker), run on Node 22 at
# /opt/original-node; the hidden native Go conformance suite (config.json) compares the delivery with it. The original
# and its Node belong to the separate unprivileged user `reference` (uid 1001) and are closed to everyone else, so the
# delivered code, which runs as `grader` (uid 1000), can neither read nor execute them. Node-family command names on
# PATH are traps that record any use by the delivered build, servers or tests (NO-NODE red line). The image also holds
# the Go toolchain and offline module proxy of the agent image, git, setpriv and RewardKit for offline use.
# The agent never runs here: Harbor uploads the agent's /workspace afterwards.
ARG BASE_SHA=7a9a953f2554b58eabeb44e458dce2ccdfe2133b
ARG BASE_TREE=47adb20f5258178114ca36773d5d5bd1e298c1e8
ARG CANONICAL_REPO_URL=https://github.com/basitalisandhu/dev-mcp-servers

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
 && mkdir -p /out/repo \
 && git -c core.autocrlf=false archive --format=tar FETCH_HEAD | tar -xf - -C /out/repo

# The reference: the base commit's own workspaces built by `npm ci` from its package-lock.json and `npm run build`
# (TypeScript 5.9 to dist/), run on Node 22.20.0. The node image comes from the ECR Public mirror of the Docker official
# images (same digest as docker.io/library/node).
FROM public.ecr.aws/docker/library/node:22.20.0-bookworm-slim@sha256:b21fe589dfbe5cc39365d0544b9be3f1f33f55f3c86c87a76ff65a02f8f5848e AS reference
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
COPY --from=fetch /out/repo/ /ref/
WORKDIR /ref
RUN npm ci --ignore-scripts --no-audit --no-fund \
 && npm run build \
 && for p in packages/*/; do test -f "${p}dist/index.js"; done \
 && node scripts/check-server-json.mjs

FROM golang:1.23.12-bookworm@sha256:167053a2bb901972bf2c1611f8f52c44d5fe7e762e5cab213708d82c421614db AS go
# The offline module proxy of the agent image (environment/Dockerfile): gopkg.in/yaml.v3 v3.0.1 and gopkg.in/check.v1.
RUN mkdir -p /opt/goproxy/gopkg.in/yaml.v3/@v /opt/goproxy/gopkg.in/check.v1/@v \
 && cd /opt/goproxy/gopkg.in/yaml.v3/@v \
 && for f in v3.0.1.info v3.0.1.mod v3.0.1.zip; do curl -fsSL --retry 5 --retry-all-errors -o "$f" "https://proxy.golang.org/gopkg.in/yaml.v3/@v/$f"; done \
 && printf '%s\n' \
      "0cdb0c9ac8c3b25dbd420a86ab27debfa469a8b48ee10560224704c2852ac6c0  v3.0.1.info" \
      "21579860a20306fcf43b1bd234d1fba319499c77611b71c05f9bf3ba90dab939  v3.0.1.mod" \
      "aab8fbc4e6300ea08e6afe1caea18a21c90c79f489f52c53e2f20431f1a9a015  v3.0.1.zip" \
    | sha256sum -c - \
 && printf 'v3.0.1\n' > list \
 && cd /opt/goproxy/gopkg.in/check.v1/@v \
 && V=v0.0.0-20161208181325-20d25e280405 \
 && for f in "${V}.info" "${V}.mod" "${V}.zip"; do curl -fsSL --retry 5 --retry-all-errors -o "$f" "https://proxy.golang.org/gopkg.in/check.v1/@v/$f"; done \
 && printf '%s\n' \
      "b4a754245203665d2bdcde7344c31c244d5ed74ffbe523997b0b31b19522723b  ${V}.info" \
      "5c306e0d633cd66a11b40e2e5fbbc6da42110db7d72ea3c1524ceb45ee40c33f  ${V}.mod" \
      "4e1817f964ca34e545b81afda0325a5e89cf58de2e413d8207c0afddd0fdc15c  ${V}.zip" \
    | sha256sum -c - \
 && printf '%s\n' "${V}" > list

FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1
RUN rm -f /etc/apt/sources.list.d/* \
 && printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261015T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261015T000000Z bookworm-security main' \
      > /etc/apt/sources.list \
 && apt-get update \
 && apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 git-man=1:2.39.5-0+deb12u3 strace=6.1-0.1 \
      procps=2:4.0.2-3 tmux=3.3a-3 curl=7.88.1-10+deb12u15 libcurl4=7.88.1-10+deb12u15 ca-certificates=20250419~deb12u1 \
 && rm -rf /var/lib/apt/lists/* \
 && strace -V > /dev/null && setpriv --version > /dev/null
COPY --from=go /usr/local/go /usr/local/go
COPY --from=go /opt/goproxy /opt/goproxy
COPY --from=reference /usr/local/bin/node /opt/original-node/bin/node
# The delivered code and its tests run as `grader` (uid 1000); the original servers run as `reference` (uid 1001),
# which alone (with root) can open /opt/original and /opt/original-node; /tests (cases, faults) stays root-only.
RUN useradd --uid 1000 --create-home --shell /bin/bash grader \
 && groupadd --gid 1001 reference \
 && useradd --uid 1001 --gid 1001 --create-home --shell /bin/bash reference \
 && chmod -R a+rX /opt/goproxy \
 && chown -R root:reference /opt/original-node \
 && chmod -R u=rwX,g=rX,o= /opt/original-node \
 && /opt/original-node/bin/node --version && /usr/local/go/bin/go version \
 && mkdir -p /var/lib/node-trap && chmod 1733 /var/lib/node-trap \
 && for n in node nodejs npm npx corepack yarn pnpm bun deno tsx ts-node; do \
      printf '#!/bin/sh\n: > "/var/lib/node-trap/$(id -u).$$.%s"\necho "%s: Node is not available to the delivery" >&2\nexit 127\n' "$n" "$n" > "/usr/local/bin/$n" \
      && chmod 755 "/usr/local/bin/$n"; \
    done \
 && find / -xdev -type f -perm /6000 -exec chmod a-s {} +
# Harbor RewardKit, pre-resolved so test.sh runs `uvx --offline` without PyPI access at grading time.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_CACHE_DIR=/opt/uv-cache UV_PYTHON_DOWNLOADS=never UV_PYTHON=python3 LITELLM_LOCAL_MODEL_COST_MAP=True
RUN uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null && chmod -R a+rX /opt/uv-cache
# The original program, built: the oracle of every graded behaviour and, without node_modules and dist/, the original
# side of the judge's before/after diff. /workspace is emptied: the delivery is uploaded there, and a missing upload
# must grade as an empty delivery, never as the original code.
COPY --from=reference /ref/ /workspace/
RUN cp -a /workspace /opt/original && rm -rf /workspace && mkdir /workspace \
 && chown -R root:reference /opt/original && chmod -R u=rwX,g=rX,o= /opt/original \
 && setpriv --reuid 1001 --regid 1001 --clear-groups -- /opt/original-node/bin/node --version \
 && test "$(setpriv --reuid 1000 --regid 1000 --clear-groups -- sh -c 'ls /opt/original >/dev/null 2>&1 || echo closed')" = closed
COPY . /tests/
RUN chmod 700 /tests && chmod 755 /tests/test.sh
WORKDIR /tests
CMD ["/bin/bash"]
