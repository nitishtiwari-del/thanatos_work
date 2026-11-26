# Starting code: remix-run/react-router at the task's base_commit. Only that commit is fetched and
# .git is dropped, so no later upstream history, branch, tag or migration commit reaches the agent.
FROM node:20-bookworm-slim@sha256:2cf067cfed83d5ea958367df9f966191a942351a2df77d6f0193e162b5febfc0 AS source
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git \
 && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/remix-run/react-router.git
ARG COMMIT=365fefc90b861c51a1a9008df5aa035f2d7dc165
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git /src/.github
# The reference tree is checked out only to warm the target-stack dependency cache. It lives
# solely in this intermediate `source` stage; the final image copies /src alone, so no reference
# (solution) code reaches any layer the agent or a `docker save` can reach.
ARG REF_COMMIT=e8e3b004d94a949372e77ce97a543bff5bc6fb89
RUN set -eux; \
    git init -q /ref; \
    git -C /ref fetch -q --depth 1 "$REPO" "$REF_COMMIT"; \
    git -C /ref checkout -q --detach FETCH_HEAD; \
    rm -rf /ref/.git
# Offline dependency cache for both the starting code and a finished solution, because
# neither the agent nor the verifier has network access. The spec's cache_steps warm the base
# dependencies from /restore/base and the target dependencies from /restore/ref.
FROM node:20-bookworm-slim@sha256:2cf067cfed83d5ea958367df9f966191a942351a2df77d6f0193e162b5febfc0 AS cache
ENV npm_config_cache=/opt/npm-cache COREPACK_HOME=/opt/corepack \
    COREPACK_ENABLE_DOWNLOAD_PROMPT=0 npm_config_store_dir=/opt/pnpm-store
COPY --from=source /src/ /restore/base/
COPY --from=source /ref/ /restore/ref/
RUN corepack enable && mkdir -p /opt/npm-cache /opt/pnpm-store
# pnpm keeps its content-addressable store outside npm_config_cache, so the store directory has
# to be named explicitly or nothing is cached for the offline restore. The base and target trees
# pin different pnpm versions, so corepack materialises each into the shared COREPACK_HOME, and
# the store is warmed from BOTH trees: the starting code and a finished migration.
RUN cd /restore/base && corepack prepare --activate \
 && pnpm install --ignore-scripts --store-dir /opt/pnpm-store
RUN cd /restore/ref && corepack prepare --activate \
 && pnpm install --ignore-scripts --store-dir /opt/pnpm-store
RUN chmod -R a+rX /opt/npm-cache /opt/pnpm-store /opt/corepack
FROM node:20-bookworm-slim@sha256:2cf067cfed83d5ea958367df9f966191a942351a2df77d6f0193e162b5febfc0
ENV DEBIAN_FRONTEND=noninteractive npm_config_cache=/opt/npm-cache \
    COREPACK_HOME=/opt/corepack COREPACK_ENABLE_DOWNLOAD_PROMPT=0 \
    npm_config_store_dir=/opt/pnpm-store \
    PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git curl bash procps python3 build-essential \
 && rm -rf /var/lib/apt/lists/*
COPY --from=cache /opt/npm-cache /opt/npm-cache
COPY --from=cache /opt/pnpm-store /opt/pnpm-store
COPY --from=cache /opt/corepack /opt/corepack
RUN corepack enable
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
USER 1000
