# Verifier image (Harbor 0.24 separate verifier). Harbor builds it from tests/ because
# task.toml sets no [verifier.environment].docker_image; the image bundles tests/ at /tests.
# The stages up to `environment` repeat environment/Dockerfile so this image builds from
# public sources alone. Keep them in sync.
# The agent never runs here: Harbor uploads the agent's /workspace after the agent finishes.

# Starting code: gofiber/fiber at the task's base_commit. Only that commit is fetched and
# .git is dropped, so no later upstream history, branch, tag or migration commit reaches the agent.
FROM golang:1.25-bookworm@sha256:3b4a11519ad929d1e1d261a12cff056f0c85b735253d7d861346b9c6f8b36437 AS source
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git \
 && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/gofiber/fiber.git
ARG COMMIT=65b0f3d48feceeb8f294ae2109852f963d969a07
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git /src/.github
# The reference tree is checked out only to warm the target-stack dependency cache. It lives
# solely in this intermediate `source` stage; the final image copies /src alone, so no reference
# (solution) code reaches any layer the agent or a `docker save` can reach.
ARG REF_COMMIT=f8f34f642fb3682c341ede7816e7cf861aa7df89
RUN set -eux; \
    git init -q /ref; \
    git -C /ref fetch -q --depth 1 "$REPO" "$REF_COMMIT"; \
    git -C /ref checkout -q --detach FETCH_HEAD; \
    rm -rf /ref/.git
# Offline dependency cache for both the starting code and a finished solution, because
# neither the agent nor the verifier has network access. The spec's cache_steps warm the base
# dependencies from /restore/base and the target dependencies from /restore/ref.
FROM golang:1.25-bookworm@sha256:3b4a11519ad929d1e1d261a12cff056f0c85b735253d7d861346b9c6f8b36437 AS cache
ENV GOPATH=/opt/gopath GOMODCACHE=/opt/gopath/pkg/mod GOFLAGS=-mod=mod GOTOOLCHAIN=local
COPY --from=source /src/ /restore/base/
COPY --from=source /ref/ /restore/ref/
RUN cd /restore/base && go mod download all
RUN cd /restore/ref && go mod download all
RUN chmod -R a+rX /opt/gopath
FROM golang:1.25-bookworm@sha256:3b4a11519ad929d1e1d261a12cff056f0c85b735253d7d861346b9c6f8b36437 AS environment
ENV DEBIAN_FRONTEND=noninteractive GOPATH=/opt/gopath GOMODCACHE=/opt/gopath/pkg/mod GOFLAGS=-mod=mod GOTOOLCHAIN=local PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git curl bash procps python3 \
 && rm -rf /var/lib/apt/lists/*
COPY --from=cache /opt/gopath/pkg/mod /opt/gopath/pkg/mod
COPY --from=source /src/ /workspace/
# Pin executable bits: packaging can drop the +x mode, which makes every script probe exit
# 126 and lets a checker pass vacuously.
RUN find /workspace -type f \( -name '*.sh' -o -name 'entrypoint*' \) -exec chmod 755 {} +
# Reuse an existing uid if the base image already ships one (node images use uid 1000),
# otherwise create it; then hand /workspace to that uid.
RUN if getent passwd 1000 >/dev/null; then \
      chown -R 1000:1000 /workspace; \
    else \
      useradd -m -u 1000 agent && chown -R 1000:1000 /workspace; \
    fi
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]

FROM environment
USER root
# Harbor RewardKit, pre-resolved so test.sh runs `uvx --offline` without PyPI at grading time.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
# harbor-rewardkit needs Python >=3.12; some base images ship an older system python, so let
# uv manage a 3.12 interpreter and cache it here. Grading stays offline because test.sh invokes
# `uvx --offline`, which reuses this cache and never reaches PyPI.
ENV UV_CACHE_DIR=/opt/uv-cache UV_PYTHON_INSTALL_DIR=/opt/uv-python UV_PYTHON=3.12 \
    LITELLM_LOCAL_MODEL_COST_MAP=True
RUN uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null \
 && chmod -R a+rX /opt/uv-cache /opt/uv-python
# The original starting code, for the judge's before/after diff. /workspace is emptied: the
# delivery is uploaded there, and a missing upload must grade as an empty delivery, never as
# the original code. Mode 0700 root-owned so no delivered code can read it.
RUN cp -a /workspace /opt/original && chmod 700 /opt/original \
 && rm -rf /workspace && mkdir /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
