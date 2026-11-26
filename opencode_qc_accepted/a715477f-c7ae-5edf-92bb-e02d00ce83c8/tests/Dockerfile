# Agent environment for zahgon/social-app-django-django-to-flask (Harbor 0.24). Harbor builds it because task.toml sets no
# [environment].docker_image. tests/Dockerfile repeats these stages; keep both in sync.

# Starting code: https://github.com/Zahgon/social-app-django at the task's base_commit. Only that commit is fetched and .git is dropped,
# so the reference commit and later history never reach the agent.
FROM python:3.12-slim-bookworm@sha256:6dd8b6dab6b3adc7812bab69eca5dbdc1a5cc690ad28306d234ffb4ef8ac9753 AS source
# Apt packages are pinned to the exact versions the digest-pinned base resolves, so the build stays reproducible.
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates=20250419~deb12u2 git=1:2.39.5-0+deb12u3 && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/Zahgon/social-app-django.git
ARG COMMIT=4544f6ba7a15aca2412fde34760be551a598630e
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git /src/.github

# Offline dependency cache for the starting dependencies and for the migration target, built as wheels
# so installs need no compiler or index. Django and Flask install side by side, so the union of the base
# commit's dependencies and the target pins is resolved once.
FROM python:3.12-slim-bookworm@sha256:6dd8b6dab6b3adc7812bab69eca5dbdc1a5cc690ad28306d234ffb4ef8ac9753 AS deps
RUN apt-get update && apt-get install -y --no-install-recommends build-essential=12.9 && rm -rf /var/lib/apt/lists/*
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_PYTHON_DOWNLOADS=never
COPY --from=source /src/ /src/
RUN set -eux; \
    cd /src; \
    printf '%s\n' Django==5.2.18 asgiref==3.13.0 Flask==3.1.3 SQLAlchemy==2.0.55 blinker==1.9.0 social-auth-core==5.2.0 pytest==8.4.2 pytest-timeout==2.4.0 coverage==7.11.3 setuptools==84.2.1 wheel==0.48.0 > /tmp/offline-requirements.txt; \
    pip wheel --no-cache-dir -w /opt/wheelhouse pip==26.2.2 setuptools==84.2.1 wheel==0.48.0; \
    pip wheel --no-cache-dir -w /opt/wheelhouse -r /tmp/offline-requirements.txt; \
    rm /tmp/offline-requirements.txt
# Locked pytest interpreter the verifier drives the submission with, so grading never depends on the
# interpreter the agent happens to leave behind in /workspace.
RUN set -eux; \
    uv venv --python python3 /opt/pytest-venv; \
    uv pip install --no-cache --python /opt/pytest-venv/bin/python --no-index --find-links /opt/wheelhouse pip==26.2.2 setuptools==84.2.1 wheel==0.48.0 pytest==8.4.2 pytest-timeout==2.4.0; \
    /opt/pytest-venv/bin/python -m pytest --version

FROM python:3.12-slim-bookworm@sha256:6dd8b6dab6b3adc7812bab69eca5dbdc1a5cc690ad28306d234ffb4ef8ac9753 AS environment
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 \
    PIP_NO_INDEX=1 PIP_FIND_LINKS=/opt/wheelhouse PIP_DISABLE_PIP_VERSION_CHECK=1
RUN apt-get update && apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 curl=7.88.1-10+deb12u15 ca-certificates=20250419~deb12u2 bash=5.2.15-2+b13 procps=2:4.0.2-3 tmux=3.3a-3 && rm -rf /var/lib/apt/lists/*
COPY --from=deps /opt/wheelhouse/ /opt/wheelhouse/
COPY --from=deps /opt/pytest-venv/ /opt/pytest-venv/
COPY --from=source /src/ /workspace/
# Both the starting stack and the migration target are importable out of the box, so a plain
# an editable, dependency-free install of the repository followed by `pytest` works offline
RUN set -eux; cd /workspace; pip install --no-cache-dir setuptools==84.2.1 wheel==0.48.0 Django==5.2.18 asgiref==3.13.0 social-auth-core==5.2.0 pytest==8.4.2 pytest-timeout==2.4.0 coverage==7.11.3 Flask==3.1.3 SQLAlchemy==2.0.55 blinker==1.9.0
RUN find /workspace -type f \( -name '*.sh' -o -name 'entrypoint*' \) -exec chmod 755 {} +
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
FROM environment
# Harbor RewardKit in its own venv: exact pin, full dependency closure hash-locked at build time, so
# test.sh runs it with no PyPI access while grading.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_PYTHON_DOWNLOADS=never LITELLM_LOCAL_MODEL_COST_MAP=True UV_CACHE_DIR=/opt/uv-cache
RUN set -eux; mkdir -p /opt/rewardkit; echo 'harbor-rewardkit==0.2.3' | uv pip compile --no-cache --python python3 --generate-hashes - -o /opt/rewardkit/requirements.lock; uv venv --python python3 /opt/rewardkit/venv; uv pip install --no-cache --python /opt/rewardkit/venv/bin/python --require-hashes -r /opt/rewardkit/requirements.lock; /opt/rewardkit/venv/bin/rewardkit --help >/dev/null
# Warms UV_CACHE_DIR so test.sh can run the same pin through `uvx --offline` with no PyPI access.
RUN set -eux; uvx --from harbor-rewardkit==0.2.3 rewardkit --help >/dev/null; uvx --offline --from harbor-rewardkit==0.2.3 rewardkit --help >/dev/null; chmod -R a+rX /opt/uv-cache
# PATH traps for the Django runtime entry points: the target stack is Flask, so a graded run that
# shells out to the old runtime records the call on stderr (captured in verifier-output.txt) and
# fails with 127 instead of silently succeeding.
RUN set -eux; mkdir -p /opt/legacy-trap; for cmd in django-admin django-admin.py; do printf '%s\n' '#!/bin/sh' 'echo "legacy-trap: the Django runtime is not available in the migrated stack: $0 $*" >&2' 'exit 127' > "/opt/legacy-trap/$cmd"; chmod 755 "/opt/legacy-trap/$cmd"; done
# The original (starting) code for the judge's before/after diff. /workspace is emptied: the delivery
# is uploaded there, and a missing upload must grade as an empty delivery, never as the original code.
RUN cp -a /workspace /opt/original && rm -rf /workspace && mkdir /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
