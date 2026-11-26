# Verifier image for man-linkfinder (Harbor 0.24 separate verifier). Harbor builds it from tests/ because task.toml
# sets no [verifier.environment].docker_image; the image bundles tests/ at /tests. The behaviour score runs the
# delivered JavaScript and the untouched Python original side by side and compares them, so the image carries both
# runtimes: Node.js 22 with js-beautify 2.0.3 for the delivery, and a pinned CPython 3.9 with jsbeautifier 2.0.3 at
# /opt/pyref that runs /opt/original (the reference LinkFinder). Python 3.12 runs Harbor RewardKit.

# Starting code: upstream LinkFinder at the task's base_commit (the reference the delivery is compared against).
FROM node:22-bookworm@sha256:0557ac14e0d45d02ed563067b82856ca5e7aa3437fa28d98d4350ea9c3d9494a AS source
ARG REPO=https://github.com/GerbenJavado/LinkFinder.git
ARG COMMIT=1debac5dace4724fd6187c06f133578dae51c86f
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git
# js-beautify 2.0.3, the one runtime dependency the delivered port needs, resolved into a node_modules tree the
# verifier links into the delivery before running it.
RUN mkdir -p /opt/jsmods && cd /opt/jsmods && npm init -y >/dev/null 2>&1 \
    && npm install --no-audit --no-fund js-beautify@2.0.3 >/dev/null 2>&1 && rm -f package.json package-lock.json

FROM python:3.12-slim-bookworm@sha256:782412e85d0f0984994c290652577d4018aff08145c85b262bb63dc0c7522254
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 NPM_CONFIG_UPDATE_NOTIFIER=false
RUN apt-get update && apt-get install -y --no-install-recommends git curl ca-certificates bash procps tmux \
    && rm -rf /var/lib/apt/lists/*
# Node.js 22 (same build as the agent image) runs the delivered JavaScript.
COPY --from=source /usr/local/bin/node /usr/local/bin/node
COPY --from=source /usr/local/lib/node_modules/ /usr/local/lib/node_modules/
RUN ln -s ../lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm \
    && node --version | grep -q '^v22\.' && npm --version >/dev/null
COPY --from=source /opt/jsmods/node_modules/ /opt/jsmods/node_modules/
RUN chmod -R a+rX /opt/jsmods
# Harbor RewardKit, pre-resolved so test.sh runs `uvx --offline` without PyPI access at grading time.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_CACHE_DIR=/opt/uv-cache UV_PYTHON_DOWNLOADS=never UV_PYTHON=python3 LITELLM_LOCAL_MODEL_COST_MAP=True
# A pinned CPython 3.9 with jsbeautifier 2.0.3 at /opt/pyref runs the original LinkFinder as the comparison reference.
RUN UV_PYTHON_DOWNLOADS=automatic uv python install 3.9 \
    && UV_PYTHON_DOWNLOADS=automatic uv venv --python 3.9 --seed /opt/pyref \
    && /opt/pyref/bin/python -m pip install --no-cache-dir jsbeautifier==2.0.3 \
    && /opt/pyref/bin/python -c 'import jsbeautifier,sys; print(sys.version); print(jsbeautifier.__version__)' \
    && chmod -R a+rX /opt/pyref
RUN uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null && chmod -R a+rX /opt/uv-cache
# The original (starting) code the delivery is compared against. /workspace stays empty: the delivery is uploaded
# there, and a missing upload must grade as an empty delivery, never as the original code.
COPY --from=source /src/ /opt/original/
RUN mkdir -p /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
