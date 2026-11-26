# Verifier image (Harbor 0.24 separate verifier). Harbor builds it from tests/ because task.toml
# sets no [verifier.environment].docker_image; the image bundles tests/ at /tests. The source stage
# repeats environment/Dockerfile. The offline npm cache is copied from the exact task image the agent
# works in (task.toml [environment].docker_image), so it is byte-for-byte the agent's and no package is
# re-resolved from the npm registry at grading time; keep that digest identical to task.toml's docker_image.
# The agent never runs here: Harbor uploads the agent's /workspace after it finishes.

FROM node:24-bookworm@sha256:934240a162082fd8b8a2f90cd5114446443f1eba1c5378f6687167ca405e6584 AS source
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/murraco/spring-boot-jwt.git
ARG COMMIT=a9d9b9bb6f7f2c27b0f060b9b5caf05e88b6d416
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git

FROM node:24-bookworm@sha256:934240a162082fd8b8a2f90cd5114446443f1eba1c5378f6687167ca405e6584
ENV DEBIAN_FRONTEND=noninteractive \
    npm_config_cache=/opt/npm-cache npm_config_audit=false npm_config_fund=false \
    UV_CACHE_DIR=/opt/uv-cache UV_PYTHON_INSTALL_DIR=/opt/uv-python UV_PYTHON_DOWNLOADS=never UV_PYTHON=3.12 \
    LITELLM_LOCAL_MODEL_COST_MAP=True
RUN apt-get update && apt-get install -y --no-install-recommends python3 git curl ca-certificates bash procps tmux \
    && rm -rf /var/lib/apt/lists/*
COPY --from=426628337772.dkr.ecr.ap-south-1.amazonaws.com/thanatos-envs@sha256:602646bedfe38ef6b69356e47c908ed8c1a5451ef5b59fe157ea90d997b02888 /opt/npm-cache /opt/npm-cache
COPY --from=ghcr.io/astral-sh/uv:0.9.5 /uv /uvx /bin/
# harbor-rewardkit 0.2.3 needs Python 3.12; bookworm ships 3.11, so uv installs a managed 3.12 at build time
# (the only step with network) and grading stays offline.
RUN UV_PYTHON_DOWNLOADS=automatic uv python install 3.12 \
    && uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null \
    && chmod -R a+rX /opt/uv-cache /opt/uv-python
# The original (starting) code for the judge's before/after diff. /workspace is emptied: the
# delivery is uploaded there, and a missing upload must grade as an empty delivery.
COPY --from=source /src/ /opt/original/
RUN mkdir -p /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
