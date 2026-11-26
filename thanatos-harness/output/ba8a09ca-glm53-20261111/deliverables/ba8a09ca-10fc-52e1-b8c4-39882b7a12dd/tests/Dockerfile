# Agent environment for restify/restify-formidable-mime-pino-upgrade (Harbor 0.24, Node profile). Harbor builds it because task.toml
# sets no [environment].docker_image. tests/Dockerfile repeats these stages plus the verifier tail;
# keep both in sync. The verifier tail needs python>=3.12 for harbor-rewardkit, so the `environment`
# stage is a python:3.12 base with the Node toolchain and an offline npm cache copied in.

# Node toolchain, pinned. Only this stage has network (build time); the agent and verifier run offline.
FROM docker.io/library/node:22-bookworm@sha256:0e5f906573693feaa1e21057ebdcfdb5bd5021f050b2dc7c9deceb629c7da2a8 AS nodetoolchain

# Starting code: https://github.com/restify/node-restify at the task's base_commit. Only that commit is fetched and .git is dropped,
# so the reference commit and later history never reach the agent.
FROM docker.io/library/python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 AS source
# apt: exact versions from a dated Debian snapshot, so a rebuild resolves the same packages after the mirror moves on (QC-I3). The list is used for the install only; /etc/apt keeps its stock sources.
RUN printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261101T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261101T000000Z bookworm-updates main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261101T000000Z bookworm-security main' > /tmp/apt-snapshot.list \
    && APT='-o Dir::Etc::SourceList=/tmp/apt-snapshot.list -o Dir::Etc::SourceParts=/dev/null -o Acquire::Retries=5' \
    && apt-get $APT update \
    && apt-get $APT install -y --no-install-recommends ca-certificates=20250419~deb12u2 git=1:2.39.5-0+deb12u3 \
    && rm -rf /var/lib/apt/lists/* /tmp/apt-snapshot.list
ARG REPO=https://github.com/restify/node-restify.git
ARG COMMIT=b1a14eee7ca9c0ef1b3142df1b5de33304d68955
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git /src/.github

# Offline npm cache for the base era plus the target dependency closure. The migration changes
# dependencies, so the target set is prefilled here: `npm ci` fills the cache from the base lockfile,
# then every target pin from the spec is added explicitly, so the target install resolves offline too.
FROM nodetoolchain AS npmcache
ENV NODE_ENV=development LANG=C.UTF-8 TZ=UTC npm_config_update_notifier=false
COPY --from=source /src/ /src/
RUN set -eux; \
    cd /src; \
    mkdir -p /out/npm-cache; \
    for attempt in 1 2 3 4 5 6; do npm ci --ignore-scripts --cache /out/npm-cache && break; [ "$attempt" = 6 ] && exit 1; sleep 10; done; \
    for pin in @noble/hashes@1.8.0 @paralleldrive/cuid2@2.3.1 @pinojs/redact@0.4.0 asap@2.0.6 dezalgo@1.0.4 formidable@3.5.4 mime@4.1.1 pino@10.4.0 pino-abstract-transport@3.0.0 pino-std-serializers@7.1.0 process-warning@5.1.1 real-require@1.0.0 sonic-boom@4.2.1 thread-stream@4.2.0; do npm cache add "$pin" --cache /out/npm-cache; done; \
    rm -rf /out/npm-cache/_cacache/tmp

FROM docker.io/library/python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 AS environment
ENV DEBIAN_FRONTEND=noninteractive LANG=C.UTF-8 TZ=UTC \
    npm_config_update_notifier=false npm_config_offline=true npm_config_audit=false \
    npm_config_fund=false npm_config_progress=false npm_config_cache=/opt/npm-cache \
    PATH=/usr/local/node/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
RUN printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261101T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261101T000000Z bookworm-updates main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261101T000000Z bookworm-security main' > /tmp/apt-snapshot.list \
    && APT='-o Dir::Etc::SourceList=/tmp/apt-snapshot.list -o Dir::Etc::SourceParts=/dev/null -o Acquire::Retries=5' \
    && apt-get $APT update \
    && apt-get $APT install -y --no-install-recommends git=1:2.39.5-0+deb12u3 curl=7.88.1-10+deb12u15 ca-certificates=20250419~deb12u2 bash=5.2.15-2+b13 procps=2:4.0.2-3 tmux=3.3a-3 build-essential=12.9 python3=3.11.2-1+b1 \
    && rm -rf /var/lib/apt/lists/* /tmp/apt-snapshot.list
COPY --from=nodetoolchain /usr/local/bin/node /usr/local/bin/node
COPY --from=nodetoolchain /usr/local/lib/node_modules /usr/local/lib/node_modules
RUN set -eux; \
    ln -sf ../lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm; \
    ln -sf ../lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx; \
    node --version; npm --version; \
    rm -rf /tmp/node-compile-cache
COPY --from=npmcache /out/npm-cache/ /opt/npm-cache/
# the agent and grader run as uid 1000 and npm writes into its cache even offline (QC-28, run_1 10-27)
RUN chmod -R a+rwX /opt/npm-cache
COPY --from=source /src/ /workspace/
RUN find /workspace -type f \( -name '*.sh' -o -name 'entrypoint*' \) -exec chmod 755 {} +
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]

FROM environment
# Harbor RewardKit in its own venv: exact pin, full dependency closure hash-locked at build time, so
# test.sh runs it with no PyPI access while grading.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_PYTHON_DOWNLOADS=never LITELLM_LOCAL_MODEL_COST_MAP=True
RUN set -eux; mkdir -p /opt/rewardkit; echo 'harbor-rewardkit==0.2.3' | uv pip compile --no-cache --python python3 --generate-hashes - -o /opt/rewardkit/requirements.lock; uv venv --python python3 /opt/rewardkit/venv; uv pip install --no-cache --python /opt/rewardkit/venv/bin/python --require-hashes -r /opt/rewardkit/requirements.lock; /opt/rewardkit/venv/bin/rewardkit --help >/dev/null
# The original (starting) code for the judge's before/after diff. /workspace is emptied: the delivery
# is uploaded there, and a missing upload must grade as an empty delivery, never as the original code.
RUN cp -a /workspace /opt/original && rm -rf /workspace && mkdir /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
