# Verifier image for britecharts webpack->Vite. Harbor builds this with tests/ as the
# build context, so everything here is either fetched or authored in-stage: nothing from
# the bundle's environment/ directory is reachable.
#
# What it must provide:
#   * Node 24 and pnpm 12.6.0, matching the agent image
#   * the same offline pnpm store, so the delivery builds with no network
#   * uv/uvx with harbor-rewardkit 0.2.3 pre-cached, so test.sh can run it with --offline
#   * /opt/original, a pristine copy of the base commit, for the judge diff
#   * /tests, holding this directory
#
# The base commit is cloned here too, which is deliberate: the verifier needs the
# pristine tree, and copying it out of the agent image is not possible from this context.

FROM node:24@sha256:14078204b6bb268c107ceff6d3c43f45a888105e5c2b18b14c32b3409d93a1b0 AS source
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      ca-certificates=20250419~deb12u1 git=1:2.39.5-0+deb12u3 \
 && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/britecharts/britecharts.git
ARG BASE_COMMIT=b71fe79f3bcc1e3f5deacef0b0062fbcce9ebccb
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$BASE_COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$BASE_COMMIT"; \
    rm -rf /src/.git /src/.github; \
    rm -f /src/.claude/skills/audit-changes/SKILL.md; \
    test ! -e /src/.git

# The offline pnpm store, built exactly as the agent image builds it: the reference
# commit's lockfile, then a re-resolution of the base commit's ranges, then each allowed
# target dependency by exact pin. All three are needed -- a frozen install caches tarballs
# but writes no registry metadata mirror, and resolving a spec offline reads the mirror.
FROM node:24@sha256:14078204b6bb268c107ceff6d3c43f45a888105e5c2b18b14c32b3409d93a1b0 AS store
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      ca-certificates=20250419~deb12u1 git=1:2.39.5-0+deb12u3 \
 && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/britecharts/britecharts.git
ARG DEPS_COMMIT=7e55149cef82dab85d4323ae1f900b3bf8606215
ENV PNPM_CONFIG_STORE_DIR=/opt/pnpm-store PNPM_CONFIG_CACHE_DIR=/opt/pnpm-cache
RUN set -eux; \
    rm -f /usr/local/bin/pnpm /usr/local/bin/pnpx; \
    npm install -g pnpm@12.6.0; \
    pnpm --version
RUN set -eux; \
    git init -q /deps; \
    git -C /deps fetch -q --depth 1 "$REPO" "$DEPS_COMMIT"; \
    git -C /deps checkout -q --detach FETCH_HEAD; \
    cd /deps && pnpm install --frozen-lockfile; \
    cd /deps && rm -f pnpm-lock.yaml && pnpm install --no-frozen-lockfile --ignore-scripts; \
    rm -rf /deps
COPY --from=source /src/ /base/
RUN set -eux; \
    cd /base; \
    node -e 'const f="package.json",p=require("/base/"+f);p.packageManager="pnpm@12.6.0";require("fs").writeFileSync(f,JSON.stringify(p,null,2)+"\n")'; \
    printf '%s\n' 'packages:' '  - packages/*' > pnpm-workspace.yaml; \
    rm -f yarn.lock .yarnrc.yml; \
    pnpm install --no-frozen-lockfile --ignore-scripts; \
    cd /; \
    rm -rf /base
RUN set -eux; \
    mkdir -p /warm; \
    cd /warm; \
    printf '%s\n' '{"name":"warm","version":"0.0.0","private":true}' > package.json; \
    for pin in \
        vite@8.3.0 @vitejs/plugin-react@6.1.1 publint@0.3.24 \
        @arethetypeswrong/cli@0.18.5 @babel/cli@7.29.7 @babel/preset-typescript@7.29.7 \
        es-check@9.8.1 typescript@6.0.3 sass@1.105.0 rimraf@2.7.1 \
        react@19.3.0 react@19.3.1 react-dom@19.3.0 \
        base-64@0.1.0 d3-array@3.2.4 d3-axis@3.0.0 d3-brush@3.0.0 d3-color@3.1.0 d3-delaunay@6.0.4 d3-dispatch@3.0.1 d3-ease@3.0.1 d3-format@3.1.2 d3-interpolate@3.0.1 d3-scale@4.0.2 d3-selection@3.0.0 d3-shape@3.2.0 d3-time@3.1.0 d3-time-format@4.1.0 d3-transition@3.0.1 d3-zoom@3.0.0 \
    ; do \
        pnpm add --ignore-scripts "$pin"; \
    done; \
    cd /; \
    rm -rf /warm

FROM node:24@sha256:14078204b6bb268c107ceff6d3c43f45a888105e5c2b18b14c32b3409d93a1b0
# PNPM_CONFIG_TRUST_LOCKFILE: pnpm 12.6 verifies a lockfile against supply-chain
# policies on install, and that read needs the FULL registry metadata document for
# every entry (metadata-full/, not the abbreviated metadata/ mirror). The verdict is
# cached per lockfile, so the reference lockfile -- verified at build time, with
# network -- installs clean and the oracle passes. A delivered lockfile is new, has no
# cached verdict, and this task asks the agent to create one, so every honest attempt
# re-verified 1890 entries offline against 36 cached full documents and died with
# ERR_PNPM_NO_OFFLINE_META, failing install and zeroing all three suites at once.
# The check is a network feature with no place in a hermetic grader, and the oracle
# could never see the breakage it caused.
ENV DEBIAN_FRONTEND=noninteractive \
    PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    CI=1 \
    PNPM_CONFIG_STORE_DIR=/opt/pnpm-store \
    PNPM_CONFIG_CACHE_DIR=/opt/pnpm-cache \
    PNPM_CONFIG_TRUST_LOCKFILE=true \
    COREPACK_ENABLE_STRICT=0 \
    UV_CACHE_DIR=/opt/uv-cache \
    UV_PYTHON_DOWNLOADS=never \
    UV_PYTHON=python3 \
    LITELLM_LOCAL_MODEL_COST_MAP=True
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      python3=3.11.2-1+b1 \
      git=1:2.39.5-0+deb12u3 \
      curl=7.88.1-10+deb12u15 \
      ca-certificates=20250419~deb12u1 \
      bash=5.2.15-2+b13 \
      procps=2:4.0.2-3 \
      tar=1.34+dfsg-1.2+deb12u1 \
      gzip=1.12-1 \
 && rm -rf /var/lib/apt/lists/*

# pnpm installed as a real global package, not through Corepack: Corepack's shim resolves
# the version from the delivery's own packageManager field and would try the registry.
RUN set -eux; \
    rm -f /usr/local/bin/pnpm /usr/local/bin/pnpx; \
    npm install -g pnpm@12.6.0; \
    pnpm --version

COPY --from=store /opt/pnpm-store/ /opt/pnpm-store/
COPY --from=store /opt/pnpm-cache/ /opt/pnpm-cache/

# rewardkit, pre-cached so test.sh can run uvx with --offline. uv supplies the
# interpreter because rewardkit 0.2.3 needs Python >= 3.12 and this base's apt has 3.11,
# so UV_PYTHON_DOWNLOADS=never from the guide cannot apply here.
COPY --from=ghcr.io/astral-sh/uv:0.9.9@sha256:f6e3549ed287fee0ddde2460a2a74a2d74366f84b04aaa34c1f19fec40da8652 /uv /uvx /bin/
ENV UV_PYTHON_INSTALL_DIR=/opt/uv-python
# UV_PYTHON_DOWNLOADS=never is set above, per the guide, so the verifier never reaches
# for an interpreter at run time. That same setting blocks `uv python install` here, so
# the download is enabled for this layer only.
RUN set -eux; \
    UV_PYTHON_DOWNLOADS=automatic uv python install 3.13; \
    UV_PYTHON=3.13 UV_PYTHON_DOWNLOADS=automatic \
      uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help > /dev/null; \
    chmod -R a+rX /opt/uv-cache /opt/uv-python

# The pristine base commit, for the judge diff. /workspace is emptied because Harbor
# fills it from the agent's artifact.
COPY --from=source /src/ /opt/original/
RUN mkdir -p /workspace

COPY . /tests/
RUN set -eux; \
    chmod 755 /tests/test.sh; \
    rm -rf /tests/__pycache__; \
    test -f /tests/test_outputs.py; \
    test -f /tests/config.json; \
    test -f /tests/judge.toml; \
    test -f /tests/reward.toml

WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
