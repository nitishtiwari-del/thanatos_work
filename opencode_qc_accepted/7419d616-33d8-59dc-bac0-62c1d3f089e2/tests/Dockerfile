# Verifier environment for zahgon/pythontr-api-django-to-starlette (Harbor 0.24). Harbor builds this
# one at run time: [verifier.environment] pins no docker_image, unlike [environment]. Every stage up
# to `FROM environment` is repeated verbatim from environment/Dockerfile, which is the source of the
# pinned agent image; keep both in sync, and add grading-only tooling after that line, never before.

# Starting code: https://github.com/Zahgon/pythontr_api at the task's base_commit. Only that
# commit is fetched and .git is dropped, so the reference commit and later history never reach the agent.
FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 AS source
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/Zahgon/pythontr_api.git
ARG COMMIT=4e16226de6f99160264aa8f0eadec96983ceacab
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git /src/.github

# Offline wheelhouse for the starting dependencies and for the migration target, built as wheels so
# installs need no compiler or index. Base and target are resolved separately: their pins may conflict.
FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 AS wheels
RUN apt-get update && apt-get install -y --no-install-recommends build-essential && rm -rf /var/lib/apt/lists/*
COPY --from=source /src/ /src/
RUN set -eux; \
    cd /src; \
    printf '%s\n' 'starlette>=0.49.3,<0.50.0' 'uvicorn>=0.39.0,<0.40.0' 'SQLAlchemy>=2.0.52,<2.1.0' 'alembic>=1.16.5,<1.17.0' 'psycopg2-binary>=2.9.5,<3.0.0' 'Pillow>=11.0.0,<11.1.0' 'python-dotenv>=1.0.0,<1.1.0' 'requests>=2.32.0,<2.33.0' 'httpx>=0.27.0,<0.29.0' 'python-multipart>=0.0.9,<0.1.0' 'gunicorn>=23.0.0,<23.1.0' 'user-agents>=2.2.0,<2.3.0' 'flake8>=3.9.2,<3.10' 'ipdb>=0.12.3,<0.13.0' 'pytest>=7.4.0,<8.4.0' > /tmp/target-requirements.txt; \
    pip wheel --no-cache-dir -w /opt/wheelhouse pip setuptools wheel 'pytest>=7.4.0,<8.4.0' 'httpx>=0.27.0,<0.29.0'; \
    pip wheel --no-cache-dir -w /opt/wheelhouse -r requirements.txt -r requirements.dev.txt; \
    pip wheel --no-cache-dir -w /opt/wheelhouse -r /tmp/target-requirements.txt; \
    rm /tmp/target-requirements.txt

FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 AS environment
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 \
    PIP_NO_INDEX=1 PIP_FIND_LINKS=/opt/wheelhouse PIP_DISABLE_PIP_VERSION_CHECK=1
RUN apt-get update && apt-get install -y --no-install-recommends git curl ca-certificates bash procps tmux && rm -rf /var/lib/apt/lists/*
COPY --from=wheels /opt/wheelhouse/ /opt/wheelhouse/
COPY --from=source /src/ /workspace/
RUN set -eux; cd /workspace; pip install --no-cache-dir -r requirements.txt -r requirements.dev.txt 'pytest>=7.4.0,<8.4.0' 'httpx>=0.27.0,<0.29.0'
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
# Grading-only wheel, backing the per-test cap in config.json's pytest_args. Every stage above
# `FROM environment` matches environment/Dockerfile, which builds the ECR-pinned agent image: a wheel
# belongs here, in the grading stage, or the agent gains a package its target stack does not pin and
# the pinned digest no longer describes the image. PIP_NO_INDEX=1 is the agent's offline default and
# has to be lifted for this one fetch.
RUN set -eux; PIP_NO_INDEX=0 pip wheel --no-cache-dir -w /opt/wheelhouse pytest-timeout==2.4.0
# The original (starting) code for the judge's before/after diff. /workspace is emptied: the delivery
# is uploaded there, and a missing upload must grade as an empty delivery, never as the original code.
RUN cp -a /workspace /opt/original && rm -rf /workspace && mkdir /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
