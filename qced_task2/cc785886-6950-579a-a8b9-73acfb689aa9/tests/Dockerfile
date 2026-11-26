# Grader image for go-gin-clean-starter_ (Harbor separate verifier; Harbor builds it from tests/
# because [verifier.environment].docker_image is not set). The agent never runs here: Harbor uploads
# the agent's /workspace after the agent finishes ([[artifacts]]).
# The grader's own CPython. harbor-rewardkit needs Python >= 3.12, which this image's application
# toolchain does not carry; the two delivered bundles grade on this exact digest.
FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 AS rewardkit

FROM golang:1.26.0-bookworm@sha256:2a0ba12e116687098780d3ce700f9ce3cb340783779646aafbabed748fa6677c
RUN apt-get update && apt-get install -y --no-install-recommends git curl ca-certificates python3 \
    && rm -rf /var/lib/apt/lists/*
ENV GOTOOLCHAIN=local CGO_ENABLED=1

ARG REPO=https://github.com/Zahgon/go-gin-clean-starter_.git
ARG BASE=bd68156a6bfc2be8bd8b7633ccab43bfde52232b
ARG GOLDEN=0e026c6fc39ac657d76d82526a813a17999fde79

# The module cache holds the base and the target module sets, so grade-time `go test` resolves
# offline. The golden commit is fetched only for its go.mod/go.sum and the clone is deleted, so no
# golden source reaches this image either.
RUN git clone -q "$REPO" /tmp/src && cd /tmp/src \
    && git checkout -q "$BASE" && go mod download \
    && mkdir /tmp/mods \
    && git show "$GOLDEN:go.mod" > /tmp/mods/go.mod \
    && git show "$GOLDEN:go.sum" > /tmp/mods/go.sum \
    && (cd /tmp/mods && go mod download) && rm -rf /tmp/mods \
    && git checkout -q "$BASE" && rm -rf .git \
    && mkdir -p /opt && cp -a /tmp/src /opt/original \
    && cd /opt/original && go build ./... && go vet ./... \
    && rm -rf /tmp/src

# Harbor RewardKit in its own venv: exact pin, full dependency closure hash-locked at build time, so
# test.sh runs it with no PyPI access while grading. The venv is bound to the 3.12 runtime copied to
# /opt/py312, a prefix that does not shadow the image's own python3.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
COPY --from=rewardkit /usr/local/ /opt/py312/
ENV UV_PYTHON_DOWNLOADS=never LITELLM_LOCAL_MODEL_COST_MAP=True
RUN set -eux; mkdir -p /opt/rewardkit; \
    echo 'harbor-rewardkit==0.2.3' | uv pip compile --no-cache --python /opt/py312/bin/python3.12 --generate-hashes - -o /opt/rewardkit/requirements.lock; \
    uv venv --python /opt/py312/bin/python3.12 /opt/rewardkit/venv; \
    uv pip install --no-cache --python /opt/rewardkit/venv/bin/python --require-hashes -r /opt/rewardkit/requirements.lock; \
    /opt/rewardkit/venv/bin/rewardkit --help >/dev/null

# /opt/original is the pristine starting code, for the judge's before/after diff, at the path test.sh
# defaults to. /workspace is emptied: the delivery is uploaded there, and a missing upload must grade
# as an empty delivery, never as the original code.
RUN rm -rf /workspace && mkdir /workspace

# The module cache above is warm, so grade-time Go builds resolve from it alone. Set after the uv
# steps, which fetch at build time and are unaffected by the Go proxy setting.
ENV GOPROXY=off GOSUMDB=off GOFLAGS=-mod=mod
COPY . /tests/
RUN chmod 755 /tests/test.sh
