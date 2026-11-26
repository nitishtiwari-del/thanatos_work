# Verifier image for the nunjucks JavaScript to Go migration (Harbor 0.24 separate verifier); it bundles tests/ at
# /tests. Grading is differential: while this image is built, the original nunjucks (the base commit installed from
# its own lockfile, run on Node 22.20.0 through reference/render.js, the same reference command line the agent image
# has at /opt/reference) renders every corpus case of config.json, and its stdout, stderr and exit status are kept
# in /opt/expected.json, readable by root only. Node is not part of the final image. At grading time the delivered
# command is built and run as the unprivileged user `grader` (uid 1000) in the same case directories; Node-family
# command names are traps that record any call.
# The agent never runs here: Harbor uploads the agent's /workspace afterwards.
ARG BASE_SHA=a3e90a92a1e38217bd9631f4cf60b010780d41a7
ARG BASE_TREE=a925e82bf56517840c0482f54ae8e29e745a0232
ARG CANONICAL_REPO_URL=https://github.com/mozilla/nunjucks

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

# The oracle: the base commit with its runtime dependencies from its own package-lock.json, on Node 22.20.0 (ECR
# Public mirror of the Docker official image). grader/record.js (config.json) renders the corpus once.
FROM public.ecr.aws/docker/library/node:22.20.0-bookworm-slim@sha256:b21fe589dfbe5cc39365d0544b9be3f1f33f55f3c86c87a76ff65a02f8f5848e AS reference
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
COPY --from=fetch /out/repo/ /ref/
WORKDIR /ref
RUN npm ci --omit=dev --ignore-scripts --no-audit --no-fund
COPY config.json /grader/config.json
RUN node -e 'const fs = require("fs"), path = require("path"); const c = require("/grader/config.json"); for (const [p, s] of Object.entries(c.source_files)) { fs.mkdirSync(path.dirname(path.join("/grader", p)), {recursive: true}); fs.writeFileSync(path.join("/grader", p), s); }' \
 && CASE_ROOT=/tmp/njk-cases NUNJUCKS_HOME=/ref node /grader/grader/record.js /grader/corpus/cases.json /grader/reference/render.js /opt/expected.json \
 && rm -rf /tmp/njk-cases

FROM golang:1.23.12-bookworm@sha256:167053a2bb901972bf2c1611f8f52c44d5fe7e762e5cab213708d82c421614db AS go

FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1
RUN rm -f /etc/apt/sources.list.d/* \
 && printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261015T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261015T000000Z bookworm-security main' \
      > /etc/apt/sources.list \
 && apt-get update \
 && apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 git-man=1:2.39.5-0+deb12u3 \
      procps=2:4.0.2-3 curl=7.88.1-10+deb12u15 libcurl4=7.88.1-10+deb12u15 ca-certificates=20250419~deb12u1 \
 && rm -rf /var/lib/apt/lists/* \
 && setpriv --version > /dev/null
COPY --from=go /usr/local/go /usr/local/go
COPY --from=reference /opt/expected.json /opt/expected.json
# The delivered build and command run as `grader` (uid 1000); the recordings and /tests stay root-only.
# Node-family command names are traps: Node is not installed here, and any call by the delivered build or command
# is recorded in /var/lib/node-trap (the work handed to the original JavaScript is an absent migration).
RUN useradd --uid 1000 --create-home --shell /bin/bash grader \
 && chown root:root /opt/expected.json && chmod 600 /opt/expected.json \
 && mkdir -p /var/lib/node-trap /opt/node-trap/bin /opt/node/bin && chmod 1733 /var/lib/node-trap \
 && for n in node nodejs npm npx corepack yarn pnpm bun deno; do \
      printf '#!/bin/sh\n: > "/var/lib/node-trap/$(id -u).$$.%s"\necho "%s: Node is not available to the delivery" >&2\nexit 127\n' "$n" "$n" > "/opt/node-trap/bin/$n" \
      && chmod 755 "/opt/node-trap/bin/$n" && cp "/opt/node-trap/bin/$n" "/usr/local/bin/$n"; \
    done \
 && cp /opt/node-trap/bin/node /opt/node/bin/node \
 && /usr/local/go/bin/go version \
 && find / -xdev -type f -perm /6000 -exec chmod a-s {} +
# Harbor RewardKit, pre-resolved so test.sh runs `uvx --offline` without PyPI access at grading time.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_CACHE_DIR=/opt/uv-cache UV_PYTHON_DOWNLOADS=never UV_PYTHON=python3 LITELLM_LOCAL_MODEL_COST_MAP=True
RUN uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null && chmod -R a+rX /opt/uv-cache
# The original repository at the base commit: the original side of the judge's before/after diff. /workspace is
# emptied: the delivery is uploaded there, and a missing upload must grade as an empty delivery.
COPY --from=fetch /out/repo/ /workspace/
RUN cp -a /workspace /opt/original && rm -rf /workspace && mkdir /workspace \
 && chmod -R go-rwx /opt/original
COPY . /tests/
RUN chmod 700 /tests && chmod 755 /tests/test.sh
WORKDIR /tests
CMD ["/bin/bash"]
