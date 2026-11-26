# Task image for rewriting validator.js 13.15.35 (JavaScript) in Go. /workspace is validatorjs/validator.js at the
# base commit. The original runs offline for probing: /opt/original is a read-only copy of the base commit,
# /opt/validator-ref/cli.mjs is the reference command line over it, and validator-node (on PATH) runs that command
# line on Node 22.23 with no npm packages installed. Go 1.25 builds offline with the standard library only. The agent
# user is uid 1000 (agent, HOME=/home/agent).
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
 && rm -f .git/FETCH_HEAD \
 && git -c gc.auto=0 reflog expire --expire=now --all \
 && test -z "$(git status --porcelain)"

FROM golang:1.25.3-bookworm@sha256:4f43b271f9673eb7bd0cb3a49cc17b08d8d6ee110277e26dbacc93c43a5a7793 AS go

FROM node:22-bookworm-slim@sha256:de170b39439eb0e5a3444ad7d60b015614a381e10fecae2e30ec9e735122f38d
ARG BASE_SHA
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
ENV DEBIAN_FRONTEND=noninteractive
RUN rm -f /etc/apt/sources.list.d/* \
 && printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261015T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261015T000000Z bookworm-security main' \
      > /etc/apt/sources.list \
 && apt-get -o Acquire::Retries=3 update \
 && apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 git-man=1:2.39.5-0+deb12u3 \
      python3=3.11.2-1+b1 procps=2:4.0.2-3 tmux=3.3a-3 \
 && rm -rf /var/lib/apt/lists/*
COPY --from=go /usr/local/go /usr/local/go
# The original at the base commit, read-only, with the reference command line over it and the command that runs it.
COPY --from=fetch /workspace /opt/original
COPY validator-ref /opt/validator-ref
RUN rm -rf /opt/original/.git \
 && chmod -R a+rX,go-w /opt/original /opt/validator-ref \
 && printf '#!/bin/sh\nexec node --no-warnings --import /opt/validator-ref/boot.mjs /opt/validator-ref/cli.mjs "$@"\n' \
      > /usr/local/bin/validator-node \
 && chmod 755 /usr/local/bin/validator-node \
 && test "$(printf 'foo@bar.com' | validator-node call isEmail)" = true \
 && test "$(validator-node call --no-input isAlpha '"Σίσυφος"' '"el-GR"')" = true \
 && userdel -r node \
 && groupadd --gid 1000 agent \
 && useradd --uid 1000 --gid 1000 --create-home --home-dir /home/agent --shell /bin/bash agent \
 && install -d -o 1000 -g 1000 /home/agent/go /home/agent/.cache /logs/artifacts
COPY --from=fetch --chown=1000:1000 /workspace /workspace
RUN git config --system --add safe.directory /workspace \
 && test "$(git -C /workspace rev-parse HEAD)" = "$BASE_SHA" \
 && test -z "$(git -C /workspace status --porcelain)" \
 && rm -rf /tmp/* /var/tmp/*
ENV GOMODCACHE=/home/agent/go/pkg/mod \
    GOCACHE=/home/agent/.cache/go-build \
    GOPATH=/home/agent/go \
    GOPROXY=off \
    GOSUMDB=off \
    GOTOOLCHAIN=local \
    GOFLAGS=-mod=mod \
    CGO_ENABLED=0 \
    LANG=C.UTF-8 \
    PATH=/usr/local/go/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
    TZ=UTC
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
