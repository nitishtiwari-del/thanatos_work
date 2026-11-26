# Verifier image for the JSONata JavaScript to Go migration (Harbor 0.24 separate verifier); it bundles tests/ at
# /tests. Grading is differential: at image build the original library (the base commit's src/jsonata.js on
# Node 22.20.0) answers every case of the corpus in config.json through the reference command line, and the answers
# are stored root-only in /opt/expected. At grading time the delivered command line is built offline and run as the
# unprivileged user `grader` (uid 1000), which can read neither the recording nor /tests. The image holds no Node:
# nothing delivered can call the original. /opt/original is the base tree, the original side of the judge's diff.
# The agent never runs here: Harbor uploads the agent's /workspace afterwards.
ARG BASE_SHA=98f23c5307cd2d99d62a04ead6a620705634330c
ARG BASE_TREE=b8d70e1c5900575031de41b948538da72664826d
ARG CANONICAL_REPO_URL=https://github.com/jsonata-js/jsonata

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

# The recording: every corpus case answered by the original library through the reference command line, each case
# against a fresh copy of the library, in UTC.
FROM public.ecr.aws/docker/library/node:22.20.0-bookworm-slim@sha256:b21fe589dfbe5cc39365d0544b9be3f1f33f55f3c86c87a76ff65a02f8f5848e AS record
COPY --from=fetch /out/original/ /ref/
COPY config.json /grader/config.json
WORKDIR /grader
RUN node -e 'const fs = require("fs"); const c = JSON.parse(fs.readFileSync("config.json", "utf8")); \
      for (const [name, text] of Object.entries(c.source_files)) { fs.mkdirSync(require("path").dirname(name), { recursive: true }); fs.writeFileSync(name, text); }' \
 && TZ=UTC JSONATA_ORIGINAL=/ref/src/jsonata.js node reference/record.js corpus/cases.jsonl /grader/recorded.jsonl \
 && test "$(wc -l < /grader/recorded.jsonl)" = "$(wc -l < corpus/cases.jsonl)"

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
 && apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 git-man=1:2.39.5-0+deb12u3 procps=2:4.0.2-3 \
      ca-certificates=20250419~deb12u1 \
 && rm -rf /var/lib/apt/lists/* \
 && setpriv --version > /dev/null
COPY --from=go /usr/local/go /usr/local/go
# Harbor RewardKit, pre-resolved so test.sh runs `uvx --offline` without PyPI access at grading time.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_CACHE_DIR=/opt/uv-cache UV_PYTHON_DOWNLOADS=never UV_PYTHON=python3 LITELLM_LOCAL_MODEL_COST_MAP=True
RUN uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null && chmod -R a+rX /opt/uv-cache
COPY --from=fetch /out/original/ /opt/original/
COPY --from=record /grader/recorded.jsonl /opt/expected/recorded.jsonl
RUN useradd --uid 1000 --create-home --shell /bin/bash grader \
 && chmod -R a+rX /opt/original \
 && chmod 700 /opt/expected && chmod 600 /opt/expected/recorded.jsonl \
 && /usr/local/go/bin/go version \
 && test "$(setpriv --reuid 1000 --regid 1000 --clear-groups -- sh -c 'cat /opt/expected/recorded.jsonl >/dev/null 2>&1 || echo closed')" = closed \
 && find / -xdev -type f -perm /6000 -exec chmod a-s {} + \
 && mkdir -p /workspace
COPY . /tests/
RUN chmod 700 /tests && chmod 755 /tests/test.sh
WORKDIR /tests
CMD ["/bin/bash"]
