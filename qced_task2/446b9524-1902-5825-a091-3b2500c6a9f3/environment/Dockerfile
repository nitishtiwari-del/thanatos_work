# Agent image for man-linkfinder: the upstream LinkFinder (Python) at its base commit in /workspace, with Node.js 22
# and an offline npm cache so the JavaScript port can be built and its one runtime dependency installed without a
# network. python3 runs the original for comparison; the basic tools match the harness requirements.

# Starting code: upstream LinkFinder at the task's base_commit, git history cut to that commit.
FROM node:22-bookworm@sha256:0557ac14e0d45d02ed563067b82856ca5e7aa3437fa28d98d4350ea9c3d9494a AS source
ARG REPO=https://github.com/GerbenJavado/LinkFinder.git
ARG COMMIT=1debac5dace4724fd6187c06f133578dae51c86f
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    git -C /src -c gc.reflogExpire=now reflog expire --all; \
    test -z "$(git -C /src status --porcelain)"

# Node.js 22 (the target runtime, from the base image), python3 (Debian bookworm, runs the original for comparison)
# and the basic tools. An offline npm cache carries js-beautify 2.0.3, the one dependency the JavaScript port needs.
FROM node:22-bookworm@sha256:0557ac14e0d45d02ed563067b82856ca5e7aa3437fa28d98d4350ea9c3d9494a
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 NPM_CONFIG_UPDATE_NOTIFIER=false
RUN apt-get update && apt-get install -y --no-install-recommends python3 python3-pip git curl ca-certificates bash procps tmux \
    && rm -rf /var/lib/apt/lists/*
# Prime an offline npm cache with js-beautify 2.0.3 and its dependency tree so `npm install` works without a network.
RUN mkdir -p /opt/npm-seed && cd /opt/npm-seed \
    && npm init -y >/dev/null 2>&1 \
    && npm install --cache /opt/npm-cache --prefer-online js-beautify@2.0.3 >/dev/null 2>&1 \
    && rm -rf /opt/npm-seed
ENV npm_config_cache=/opt/npm-cache
RUN npm config set cache /opt/npm-cache --global && chmod -R a+rX /opt/npm-cache
COPY --from=source --chown=1000:1000 /src/ /workspace/
RUN git config --system --add safe.directory /workspace
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
