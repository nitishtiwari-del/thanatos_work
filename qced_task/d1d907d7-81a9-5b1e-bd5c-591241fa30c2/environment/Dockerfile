# Agent environment for zahgon/pythontr-api-django-to-flask (Harbor 0.24). Harbor builds it because task.toml sets no
# [environment].docker_image. tests/Dockerfile repeats these stages; keep both in sync.

# Starting code: https://github.com/Zahgon/pythontr_api at the task's base_commit. Only that commit is fetched and .git is dropped,
# so the reference commit and later history never reach the agent.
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
    printf '%s\n' Flask==3.0.3 Flask-SQLAlchemy==3.1.1 Flask-Migrate==4.0.7 Flask-Babel==4.0.0 Flask-Cors==4.0.2 Flask-Login==0.6.3 Flask-Admin==1.6.1 marshmallow==3.21.3 SQLAlchemy==2.0.55 alembic==1.13.3 Werkzeug==3.0.6 WTForms==3.0.1 itsdangerous==2.2.0 asgiref==3.8.1 psycopg2-binary==2.9.13 Pillow==11.0.0 python-dotenv==1.0.1 requests==2.32.5 gunicorn==22.0.0 user-agents==2.2.0 > /tmp/target-requirements.txt; \
    pip wheel --no-cache-dir -w /opt/wheelhouse pip setuptools wheel pytest==7.4.4 coverage==7.16.2 flake8==3.9.2; \
    pip wheel --no-cache-dir -w /opt/wheelhouse -r requirements.txt; \
    pip wheel --no-cache-dir -w /opt/wheelhouse -r /tmp/target-requirements.txt; \
    rm /tmp/target-requirements.txt

FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 AS environment
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 \
    PIP_NO_INDEX=1 PIP_FIND_LINKS=/opt/wheelhouse PIP_DISABLE_PIP_VERSION_CHECK=1
RUN apt-get update && apt-get install -y --no-install-recommends git curl ca-certificates bash procps tmux && rm -rf /var/lib/apt/lists/*
COPY --from=wheels /opt/wheelhouse/ /opt/wheelhouse/
COPY --from=source /src/ /workspace/
RUN set -eux; cd /workspace; pip install --no-cache-dir -r requirements.txt pytest==7.4.4 coverage==7.16.2 flake8==3.9.2
RUN find /workspace -type f \( -name '*.sh' -o -name 'entrypoint*' \) -exec chmod 755 {} +
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
