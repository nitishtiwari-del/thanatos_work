# Verifier image for the validator.js JavaScript to Go rewrite. The reference command line over the original library
# (the base commit on Node 22.23) is run over the corpus of config.json at build time and its results are kept
# root-only in /opt/validator-grader/expected.jsonl; the final image has Go 1.25 to build the delivery, no Node at
# all, and Node-family command names that are traps recording any call.
ARG BASE_SHA=7a8079709cd4cb27b2a1846e6f6508d68c9d928f
ARG BASE_TREE=1d47e3a07d991021b19df9ace4f640b1eafff764
ARG REPO_URL=https://github.com/validatorjs/validator.js

FROM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS fetch
ARG BASE_SHA
ARG BASE_TREE
ARG REPO_URL
SHELL ["/bin/sh", "-o", "pipefail", "-c"]
RUN git init -q /workspace \
 && cd /workspace \
 && git fetch -q --depth=1 --no-tags "$REPO_URL" "$BASE_SHA" \
 && git -c advice.detachedHead=false checkout -q FETCH_HEAD \
 && test "$(git rev-parse HEAD)" = "$BASE_SHA" \
 && test "$(git rev-parse 'HEAD^{tree}')" = "$BASE_TREE" \
 && rm -rf .git

# The original on the same Node as the task image records its result (output, error output, exit status) for every
# case of the corpus.
FROM node:22-bookworm-slim@sha256:de170b39439eb0e5a3444ad7d60b015614a381e10fecae2e30ec9e735122f38d AS record
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
ENV DEBIAN_FRONTEND=noninteractive LANG=C.UTF-8 TZ=UTC
RUN rm -f /etc/apt/sources.list.d/* \
 && printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261015T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261015T000000Z bookworm-security main' \
      > /etc/apt/sources.list \
 && apt-get -o Acquire::Retries=3 update \
 && apt-get install -y --no-install-recommends python3=3.11.2-1+b1 \
 && rm -rf /var/lib/apt/lists/*
COPY --from=fetch /workspace /opt/original
COPY validator-ref /opt/validator-ref
RUN printf '#!/bin/sh\nexec node --no-warnings --import /opt/validator-ref/boot.mjs /opt/validator-ref/cli.mjs "$@"\n' \
      > /usr/local/bin/validator-node \
 && chmod 755 /usr/local/bin/validator-node \
 && test "$(printf 'foo@bar.com' | validator-node call isEmail)" = true
COPY config.json test_outputs.py /record/
RUN python3 -I /record/test_outputs.py --record /record/expected.jsonl

FROM golang:1.25.3-bookworm@sha256:4f43b271f9673eb7bd0cb3a49cc17b08d8d6ee110277e26dbacc93c43a5a7793 AS go

FROM python:3.12-slim-bookworm@sha256:6a0e06f5ba0b373d051aabd3fffb9b873f27f9a2a3a14bcbe37dee6f0e3bbc70
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1
RUN rm -f /etc/apt/sources.list.d/* \
 && printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261015T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261015T000000Z bookworm-security main' \
      > /etc/apt/sources.list \
 && apt-get -o Acquire::Retries=3 update \
 && apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 git-man=1:2.39.5-0+deb12u3 procps=2:4.0.2-3 \
 && rm -rf /var/lib/apt/lists/*
COPY --from=go /usr/local/go /usr/local/go
# Delivered code builds and runs as `grader` (uid 1000); /tests and the recordings stay root-only.
RUN useradd --uid 1000 --create-home --shell /bin/bash grader \
 && /usr/local/go/bin/go version \
 && find / -xdev -type f -perm /6000 -exec chmod a-s {} +
# Node-family command names are traps: no Node is installed here, and any call by the delivered build or command is
# recorded in /var/lib/node-trap (the work handed to the original JavaScript is an absent migration).
RUN mkdir -p /var/lib/node-trap /opt/node-trap/bin && chmod 1733 /var/lib/node-trap \
 && for n in node nodejs npm npx corepack yarn pnpm deno bun qjs d8 validator-node; do \
      printf '#!/bin/sh\n: > "/var/lib/node-trap/$(id -u).$$.%s"\necho "%s: Node is not available to the delivery" >&2\nexit 127\n' "$n" "$n" > "/opt/node-trap/bin/$n" \
      && chmod 755 "/opt/node-trap/bin/$n" && cp "/opt/node-trap/bin/$n" "/usr/local/bin/$n" \
      && if [ ! -e "/usr/bin/$n" ]; then cp "/opt/node-trap/bin/$n" "/usr/bin/$n"; fi; \
    done \
 && test "$(setpriv --reuid 1000 --regid 1000 --clear-groups -- sh -c 'node -v 2>/dev/null; echo $?')" = 127 \
 && test -n "$(ls -A /var/lib/node-trap)" && rm -f /var/lib/node-trap/*
# Harbor RewardKit, pre-resolved so test.sh runs `uvx --offline` without PyPI access at grading time.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_CACHE_DIR=/opt/uv-cache UV_PYTHON_DOWNLOADS=never UV_PYTHON=python3 LITELLM_LOCAL_MODEL_COST_MAP=True
RUN uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null && chmod -R a+rX /opt/uv-cache
COPY --from=record /record/expected.jsonl /opt/validator-grader/expected.jsonl
# /workspace is emptied: the delivery is uploaded there, and a missing upload must grade as an empty delivery. The
# judge's diff is taken against the base commit in the delivery's own git history (judge_evidence.py).
RUN rm -rf /workspace && mkdir /workspace \
 && chmod 700 /opt/validator-grader && chmod 600 /opt/validator-grader/expected.jsonl \
 && test "$(setpriv --reuid 1000 --regid 1000 --clear-groups -- sh -c 'cat /opt/validator-grader/expected.jsonl >/dev/null 2>&1 || echo closed')" = closed
COPY . /tests/
RUN chmod 700 /tests && chmod 755 /tests/test.sh
WORKDIR /tests
CMD ["/bin/bash"]
