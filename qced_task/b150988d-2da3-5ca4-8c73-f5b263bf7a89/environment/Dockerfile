# Agent environment for zahgon/librecrawl-flask-to-fastapi (Harbor 0.24). Harbor builds it because task.toml sets no
# [environment].docker_image. tests/Dockerfile repeats these stages; keep both in sync.

# Starting code: https://github.com/Zahgon/LibreCrawl at the task's base_commit. Only that commit is fetched and .git is dropped,
# so the reference commit and later history never reach the agent.
FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 AS source
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/Zahgon/LibreCrawl.git
ARG COMMIT=3c710d8ac8fca784e935a6de693af30e427cc899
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
    printf '%s\n' fastapi==0.156.2 starlette==1.9.0 'uvicorn[standard]==0.54.0' jinja2==3.1.6 itsdangerous==2.2.0 requests==2.31.0 beautifulsoup4==4.12.2 urllib3==2.0.7 playwright==1.64.0 nest-asyncio==1.5.8 psutil==7.2.2 bcrypt==4.1.2 markdown==3.11.2 python-dotenv==1.2.4 > /tmp/target-requirements.txt; \
    pip wheel --no-cache-dir -w /opt/wheelhouse pip setuptools wheel pytest==9.1.1 httpx==0.28.1; \
    if [ -n "-r requirements.txt" ]; then pip wheel --no-cache-dir -w /opt/wheelhouse -r requirements.txt; fi; \
    pip wheel --no-cache-dir -w /opt/wheelhouse -r /tmp/target-requirements.txt; \
    rm /tmp/target-requirements.txt

FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 AS environment
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 \
    PIP_NO_INDEX=1 PIP_FIND_LINKS=/opt/wheelhouse PIP_DISABLE_PIP_VERSION_CHECK=1
RUN apt-get update && apt-get install -y --no-install-recommends git curl ca-certificates bash procps tmux && rm -rf /var/lib/apt/lists/*
COPY --from=wheels /opt/wheelhouse/ /opt/wheelhouse/
COPY --from=source /src/ /workspace/
RUN set -eux; cd /workspace; pip install --no-cache-dir -r requirements.txt pytest==9.1.1 httpx==0.28.1
RUN find /workspace -type f \( -name '*.sh' -o -name 'entrypoint*' \) -exec chmod 755 {} +
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
