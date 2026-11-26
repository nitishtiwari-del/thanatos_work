# Britecharts, webpack to Vite. One image, used twice by Harbor: as the agent's
# environment, and as a fresh container for grading with tests/ mounted at /tests.
#
# The whole migration this task asks for is public upstream history, so the single most
# important property of this file is that no layer carries anything from after the base
# commit: no .git, no branches, no tags, no lockfile from the finished state, no source
# from it. Dependencies for the target stack are needed offline, so they are fetched in a
# throwaway stage that materialises the finished tree, keeps only the package store it
# produced, and is then discarded.

# ---------------------------------------------------------------------------
# Stage 1: the starting code, at the base commit, with no history.
# ---------------------------------------------------------------------------
FROM node:24@sha256:14078204b6bb268c107ceff6d3c43f45a888105e5c2b18b14c32b3409d93a1b0 AS source
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates=20250419~deb12u1 git=1:2.39.5-0+deb12u3 \
 && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/britecharts/britecharts.git
ARG BASE_COMMIT=b71fe79f3bcc1e3f5deacef0b0062fbcce9ebccb
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$BASE_COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$BASE_COMMIT"; \
    # The CI workflows name the target pipeline, so they go.
    rm -rf /src/.github; \
    # This note tells a reader "Yarn 3 via Corepack -- never npm or pnpm in this repo",
    # which directly contradicts the migration the task asks for. Leaving it in would
    # penalise an agent for following the repository's own stated convention.
    rm -f /src/.claude/skills/audit-changes/SKILL.md; \
    # No history, no refs, nothing that points past the base commit.
    rm -rf /src/.git; \
    test ! -e /src/.git

# ---------------------------------------------------------------------------
# Stage 2: the Yarn cache for the starting code, so the original build runs offline.
# ---------------------------------------------------------------------------
FROM node:24@sha256:14078204b6bb268c107ceff6d3c43f45a888105e5c2b18b14c32b3409d93a1b0 AS yarncache
ENV YARN_ENABLE_GLOBAL_CACHE=1 YARN_GLOBAL_FOLDER=/opt/yarn-cache
COPY --from=source /src/ /restore/
RUN set -eux; \
    cd /restore; \
    node .yarn/releases/yarn-3.8.7.cjs --version; \
    node .yarn/releases/yarn-3.8.7.cjs install --mode=skip-build; \
    test -d /opt/yarn-cache

# ---------------------------------------------------------------------------
# Stage 3: the pnpm store for the target stack.
#
# The finished tree is materialised here only to drive `pnpm install`, which populates
# the content-addressable store and the registry metadata cache. Neither carries source
# or a lockfile, and the tree is never copied forward -- only /opt/pnpm-store and
# /opt/pnpm-cache reach the final image. That is what lets the agent resolve and install
# the target dependencies with no network while still having to write its own lockfile.
# ---------------------------------------------------------------------------
FROM node:24@sha256:14078204b6bb268c107ceff6d3c43f45a888105e5c2b18b14c32b3409d93a1b0 AS pnpmstore
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates=20250419~deb12u1 git=1:2.39.5-0+deb12u3 \
 && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/britecharts/britecharts.git
ARG DEPS_COMMIT=7e55149cef82dab85d4323ae1f900b3bf8606215
RUN set -eux; \
    corepack enable; \
    corepack prepare pnpm@12.6.0 --activate; \
    pnpm --version; \
    pnpm config set --global store-dir /opt/pnpm-store; \
    pnpm config set --global cache-dir /opt/pnpm-cache; \
    git init -q /deps; \
    git -C /deps fetch -q --depth 1 "$REPO" "$DEPS_COMMIT"; \
    git -C /deps checkout -q --detach FETCH_HEAD; \
    cd /deps && pnpm install --frozen-lockfile; \
    cd /deps && rm -f pnpm-lock.yaml && pnpm install --no-frozen-lockfile --ignore-scripts; \
    rm -rf /deps; \
    test -d /opt/pnpm-store && test -d /opt/pnpm-cache
# Resolve the BASE commit's dependency ranges too.
#
# The step above caches exactly the versions the finished state locks. That is not enough:
# the agent starts from the base commit, whose manifests carry ranges like
# "@babel/core": "^7.17.5", and resolving a range offline needs registry metadata for
# every candidate version, not just the one the finished state happened to pick. Without
# this the agent's first `pnpm install` dies with
# "Failed to resolve @babel/core@^7.17.5 in package mirror", which would make the task
# impossible rather than hard.
#
# A pnpm workspace is synthesised over the base commit's own package.json files, with no
# lockfile, so pnpm performs a full range resolution and caches the metadata for it.
COPY --from=source /src/ /base/
RUN set -eux; \
    cd /base; \
    node -e 'const f="package.json",p=require("/base/"+f);p.packageManager="pnpm@12.6.0";require("fs").writeFileSync(f,JSON.stringify(p,null,2)+"\n")'; \
    printf '%s\n' 'packages:' '  - packages/*' > pnpm-workspace.yaml; \
    rm -f yarn.lock .yarnrc.yml; \
    pnpm install --no-frozen-lockfile --ignore-scripts; \
    cd /; \
    rm -rf /base

# Warm a metadata mirror for every target dependency the migration is allowed to add.
#
# Resolving the finished state's own lockfile is not sufficient and this was measured, not
# assumed: after that step the store held vite's tarball while
# `pnpm add vite@8.3.0 --offline` still failed with ERR_PNPM_NO_OFFLINE_META and
# /opt/pnpm-cache held 2,085 mirrors with no vite.jsonl among them. Resolving each package
# by the exact pin the agent is allowed to use is explicit, verifiable, and matches the
# list instruction.md publishes, so the two cannot drift apart silently.
RUN set -eux; \
    mkdir -p /warm; \
    cd /warm; \
    printf '%s\n' '{"name":"warm","version":"0.0.0","private":true}' > package.json; \
    for pin in \
        vite@8.3.0 \
        @vitejs/plugin-react@6.1.1 \
        publint@0.3.24 \
        @arethetypeswrong/cli@0.18.5 \
        @babel/cli@7.29.7 \
        @babel/preset-typescript@7.29.7 \
        es-check@9.8.1 \
        typescript@6.0.3 \
        sass@1.105.0 \
        rimraf@2.7.1 \
    ; do \
        pnpm add --ignore-scripts "$pin"; \
    done; \
    cd /; \
    rm -rf /warm

# ---------------------------------------------------------------------------
# Stage 4: the uv binary, pinned, used below to build the rewardkit virtualenv.
#
# rewardkit 0.2.3 requires Python >= 3.12 and this base image carries 3.11, so the
# interpreter has to come from somewhere. It is installed in the FINAL stage rather than
# here and copied: a virtualenv records an absolute path to its interpreter, and a
# uv-managed CPython lives under uv's own data directory, so copying the venv alone
# between stages leaves it pointing at an interpreter that is not there.
# ---------------------------------------------------------------------------
FROM ghcr.io/astral-sh/uv:0.9.9@sha256:f6e3549ed287fee0ddde2460a2a74a2d74366f84b04aaa34c1f19fec40da8652 AS uvbin

# ---------------------------------------------------------------------------
# Final image.
# ---------------------------------------------------------------------------
FROM node:24@sha256:14078204b6bb268c107ceff6d3c43f45a888105e5c2b18b14c32b3409d93a1b0
# PNPM_CONFIG_TRUST_LOCKFILE: pnpm's supply-chain policy check reads full registry
# metadata, which no offline mirror can serve for a lockfile this image never saw.
# Set here as well as in tests/Dockerfile, where the long rationale lives, so the
# agent's own installs behave the same way the grader's do.
ENV DEBIAN_FRONTEND=noninteractive \
    PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    CI=1 \
    YARN_ENABLE_GLOBAL_CACHE=1 \
    YARN_GLOBAL_FOLDER=/opt/yarn-cache \
    PNPM_HOME=/usr/local/bin \
    PNPM_CONFIG_STORE_DIR=/opt/pnpm-store \
    PNPM_CONFIG_CACHE_DIR=/opt/pnpm-cache \
    PNPM_CONFIG_TRUST_LOCKFILE=true \
    COREPACK_ENABLE_STRICT=0
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      python3=3.11.2-1+b1 \
      git=1:2.39.5-0+deb12u3 \
      ca-certificates=20250419~deb12u1 \
      bash=5.2.15-2+b13 \
      procps=2:4.0.2-3 \
      tar=1.34+dfsg-1.2+deb12u1 \
      gzip=1.12-1 \
 && rm -rf /var/lib/apt/lists/*

# The target package manager, pinned to the version the migration lands on.
# COREPACK_ENABLE_STRICT=0 above is required, not incidental: the base commit's
# package.json pins packageManager to yarn@3.8.7, and Corepack's strict mode refuses to
# run pnpm underneath that pin -- so without it the target toolchain is unusable until
# the agent happens to rewrite that field.
# Installed as a real global package, not through Corepack. Corepack's shim resolves the
# version from the repository's own `packageManager` field, which at the base commit pins
# yarn@3.8.7; invoked as pnpm it then tries to fetch a pnpm from the registry, which an
# offline agent cannot do. Removing the shim and installing pnpm properly makes the target
# toolchain work regardless of what the repository pins.
RUN set -eux; \
    rm -f /usr/local/bin/pnpm /usr/local/bin/pnpx; \
    npm install -g pnpm@12.6.0; \
    pnpm --version

# Warm pnpm's own self-resolution cache.
#
# pnpm 12 treats a `packageManager` field as a config dependency and resolves it against
# the registry before doing anything else, so an offline agent whose repository pins
# pnpm@12.6.0 fails with ERR_PNPM_BAD_CONFIG_DEP before any install starts. Resolving it
# once here, while the build still has network, puts that metadata and tarball in the
# cache the agent will use.
RUN set -eux; \
    mkdir -p /tmp/warm; \
    cd /tmp/warm; \
    printf '%s\n' '{"name":"warm","version":"0.0.0","private":true,"packageManager":"pnpm@12.6.0"}' > package.json; \
    pnpm install; \
    cd /; \
    rm -rf /tmp/warm

# rewardkit, used only by the grading container. uv supplies the interpreter, because
# rewardkit 0.2.3 needs Python >= 3.12 and this image's apt only offers 3.11.
COPY --from=uvbin /uv /usr/local/bin/uv
ENV UV_PYTHON_INSTALL_DIR=/opt/uv-python UV_CACHE_DIR=/opt/uv-cache
RUN set -eux; \
    uv python install 3.13; \
    uv venv --python 3.13 /opt/rewardkit; \
    uv pip install --python /opt/rewardkit/bin/python 'harbor-rewardkit==0.2.3'; \
    /opt/rewardkit/bin/rewardkit --help > /dev/null; \
    /opt/rewardkit/bin/python -c 'import rewardkit; print("rewardkit import ok")'

COPY --from=pnpmstore /opt/pnpm-store/ /opt/pnpm-store/
COPY --from=pnpmstore /opt/pnpm-cache/ /opt/pnpm-cache/
COPY --from=yarncache /opt/yarn-cache/ /opt/yarn-cache/

# The agent's starting state.
COPY --from=source /src/ /workspace/

# An unreadable reference copy of the starting state. test.sh diffs the delivery against
# it to build the reviewer's diff. Mode 0700 and root ownership keep it away from the
# agent, which runs as uid 1000.
COPY --from=source /src/ /opt/pristine/
RUN chown -R 0:0 /opt/pristine && chmod 700 /opt/pristine

# The specification the grading suites check against. Authored as a file beside this
# Dockerfile rather than a heredoc: images are built by the classic (non-BuildKit)
# builder, which parses a heredoc but never feeds its body to the shell, so
#   RUN cat > /workspace/TARGET_API.md <<'TARGET_API'
# silently produced a 0-byte spec and left the agent with nothing to build against.
COPY TARGET_API.md /workspace/TARGET_API.md

# The package store and caches have to be readable, and writable, by the agent: pnpm
# hard-links from the store into node_modules and will want to write its own metadata.
RUN set -eux; \
    chown -R 1000:1000 /workspace /opt/pnpm-store /opt/pnpm-cache /opt/yarn-cache; \
    # Packaging can drop the executable bit, which makes every script probe exit 126 and
    # lets a checker pass vacuously.
    find /workspace -type f -name '*.sh' -exec chmod 755 {} +; \
    # -s, not -f: the spec is the whole task statement, and an empty one passed -f
    # while leaving the agent nothing to build against.
    test -s /workspace/TARGET_API.md; \
    test -s /workspace/package.json; \
    test ! -e /workspace/.git; \
    test ! -e /workspace/.github

# Corepack must not try the registry at run time. Set only here: as a build-time ENV it
# would block the download above that installs pnpm in the first place.
ENV COREPACK_ENABLE_NETWORK=0

WORKDIR /workspace
USER 1000
ENTRYPOINT []
CMD ["bash"]
