# Agent image for man-bump-my-version: callowayproject/bump-my-version (Python) at the task's base_commit in /workspace
# (a shallow clone of that one commit, clean, HEAD == base_commit), Node.js 20 from the pinned official image, git,
# libfaketime, and the original command runnable for comparison: CPython 3.12 from the pinned official image with
# the original and its pinned dependency tree in the virtual environment /opt/bmv-original
# (/opt/bmv-original/bin/bump-my-version; sources under /opt/bmv-original/lib/python3.12/site-packages, the CPython
# standard library under /usr/local/lib/python3.12). Debian's python3 stays on PATH for the harness. The agent user is
# uid 1000 with HOME=/home/agent; /workspace is writable by every user.

FROM node:20-bookworm@sha256:8f693eaa7e0a8e71560c9a82b55fd54c2ae920a2ba5d2cde28bac7d1c01c9ba5 AS source
ARG REPO=https://github.com/callowayproject/bump-my-version.git
ARG COMMIT=22dbc5c88dba0ce5552078b48278d96467264b6d
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

FROM python:3.12-slim-bookworm@sha256:782412e85d0f0984994c290652577d4018aff08145c85b262bb63dc0c7522254 AS cpython

FROM node:20-bookworm@sha256:8f693eaa7e0a8e71560c9a82b55fd54c2ae920a2ba5d2cde28bac7d1c01c9ba5
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 LANG=C.UTF-8 LC_ALL=C.UTF-8 \
    NPM_CONFIG_UPDATE_NOTIFIER=false
RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends git faketime libfaketime curl ca-certificates bash procps tmux; \
    rm -rf /var/lib/apt/lists/*; \
    node --version | grep -q '^v20\.'; \
    python3 --version; \
    usermod -l agent -d /home/agent -m node; \
    groupmod -n agent node; \
    test "$(id -u agent)" = 1000
COPY --from=cpython /usr/local/bin/python3.12 /usr/local/bin/python3.12
COPY --from=cpython /usr/local/lib/python3.12/ /usr/local/lib/python3.12/
COPY --from=cpython /usr/local/lib/libpython3.12.so.1.0 /usr/local/lib/libpython3.12.so.1.0
COPY --from=source /src/ /workspace/
# The original's dependency tree, pinned to the versions of its uv.lock for CPython 3.12 on Linux.
RUN set -eux; \
    ldconfig; \
    /usr/local/bin/python3.12 -m venv /opt/bmv-original; \
    printf '%s\n' annotated-types==0.8.0 anyio==4.16.0 bracex==3.2 click==8.5.0 h11==0.16.0 httpcore2==2.16.0 \
        httpx2==2.16.0 idna==3.20 markdown-it-py==4.2.0 mdurl==0.1.2 prompt-toolkit==3.0.53 pydantic==2.14.2 \
        pydantic-core==2.50.2 pydantic-settings==2.16.2 pygments==2.21.0 python-dotenv==1.2.4 questionary==2.1.1 \
        rich==15.0.0 rich-click==1.9.9 tomlkit==0.15.2 truststore==0.10.5 typing-extensions==4.16.0 \
        typing-inspection==0.4.4 wcmatch==11.2 wcwidth==0.9.4 > /tmp/requirements.txt; \
    /opt/bmv-original/bin/pip install --no-cache-dir -q -r /tmp/requirements.txt; \
    cp -a /workspace /tmp/bmv-src; rm -rf /tmp/bmv-src/.git; \
    /opt/bmv-original/bin/pip install --no-cache-dir -q --no-deps /tmp/bmv-src; \
    rm -rf /tmp/bmv-src /tmp/requirements.txt; \
    /opt/bmv-original/bin/bump-my-version --version | grep -q '1\.8\.1'; \
    find /opt/bmv-original -name __pycache__ -prune -exec rm -rf {} +; \
    chmod -R a+rX /opt/bmv-original /usr/local/lib/python3.12
# No Mercurial, as in the graded runs (the base image ships it).
RUN apt-get purge -y mercurial mercurial-common && rm -rf /var/lib/apt/lists/* && ! command -v hg
# The git identity and defaults the graded runs use.
RUN git config --system user.name "Case Runner" \
    && git config --system user.email runner@example.invalid \
    && git config --system init.defaultBranch main \
    && git config --system advice.detachedHead false \
    && git config --system --add safe.directory /workspace \
    && chmod -R a+rwX /workspace
ENV HOME=/home/agent
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
