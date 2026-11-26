# Agent environment for openstack/sushy-tools-flask-to-fastapi (Harbor 0.24). Harbor builds it because task.toml sets no
# [environment].docker_image. tests/Dockerfile repeats these stages; keep both in sync.

# Starting code: https://github.com/openstack/sushy-tools at the task's base_commit. Only that commit is fetched and .git is dropped,
# so the reference commit and later history never reach the agent.
FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 AS source
# apt: exact versions from a dated Debian snapshot, so a rebuild resolves the same packages after the mirror moves on (QC-I3). The list is used for the install only; /etc/apt keeps its stock sources.
RUN printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261101T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261101T000000Z bookworm-updates main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261101T000000Z bookworm-security main' > /tmp/apt-snapshot.list \
    && APT='-o Dir::Etc::SourceList=/tmp/apt-snapshot.list -o Dir::Etc::SourceParts=/dev/null -o Acquire::Retries=5' \
    && apt-get $APT update \
    && apt-get $APT install -y --no-install-recommends ca-certificates=20250419~deb12u2 git=1:2.39.5-0+deb12u3 \
    && rm -rf /var/lib/apt/lists/* /tmp/apt-snapshot.list
ARG REPO=https://github.com/openstack/sushy-tools.git
ARG COMMIT=81ac261cf1a5e525af048d1a757f83a1afc2ab6b
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git /src/.github

# Offline wheelhouse for the starting dependencies and for the migration target, built as wheels so
# installs need no compiler or index. Base and target are resolved separately: their pins may conflict.
FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 AS wheels
RUN printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261101T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261101T000000Z bookworm-updates main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261101T000000Z bookworm-security main' > /tmp/apt-snapshot.list \
    && APT='-o Dir::Etc::SourceList=/tmp/apt-snapshot.list -o Dir::Etc::SourceParts=/dev/null -o Acquire::Retries=5' \
    && apt-get $APT update \
    && apt-get $APT install -y --no-install-recommends build-essential=12.9 pkg-config=1.8.1-1 libvirt-dev=9.0.0-4+deb12u2 \
    && rm -rf /var/lib/apt/lists/* /tmp/apt-snapshot.list
COPY --from=source /src/ /src/
# Optional constraints (spec.pip_constraints) pin the whole closure so both eras resolve reproducibly.
RUN set -eux; \
    cd /src; \
    printf '%s\n' annotated-doc==0.0.5 annotated-types==0.8.0 anyio==4.15.1 autopage==0.6.0 bcrypt==5.0.0 blinker==1.9.0 certifi==2026.7.22 'cffi==2.1.1 ; platform_python_implementation != '"'"'PyPy'"'"'' charset-normalizer==3.5.2 click==8.5.0 cliff==4.16.0 cmd2==4.3.0 coverage==7.16.2 cryptography==50.0.2 decorator==5.3.1 dogpile-cache==1.5.0 fastapi==0.143.2 fixtures==4.3.2 flask==3.1.3 h11==0.16.0 httpcore==1.0.9 httpx==0.28.1 idna==3.20 iso8601==2.1.0 itsdangerous==2.2.0 jinja2==3.1.6 jmespath==1.1.0 jsonpatch==1.35 jsonpointer==3.2.1 keystoneauth1==5.18.1 'legacy-cgi==2.6.4 ; python_full_version >= '"'"'3.13'"'"'' libvirt-python==12.8.0 markdown-it-py==4.2.0 markupsafe==3.0.4 mdurl==0.1.2 munch==4.0.0 openstacksdk==4.21.0 opentelemetry-api==1.45.1 os-service-types==1.9.0 oslotest==6.1.1 packaging==26.3 pbr==7.1.3 platformdirs==4.13.0 prettytable==3.18.0 prompt-toolkit==3.0.53 psutil==7.2.2 'pycparser==3.11 ; implementation_name != '"'"'PyPy'"'"' and platform_python_implementation != '"'"'PyPy'"'"'' pydantic==2.14.1 pydantic-core==2.50.1 pygments==2.21.0 pyperclip==1.11.0 python-subunit==1.4.6 pyyaml==6.0.3 requests==2.34.2 rich==15.0.0 rich-argparse==1.8.0 setuptools==84.0.0 starlette==1.8.0 stestr==4.2.1 stevedore==5.9.1 tenacity==9.2.1 testtools==2.9.1 tomlkit==0.15.1 typing-extensions==4.16.0 typing-inspection==0.4.4 urllib3==2.8.0 uvicorn==0.54.0 voluptuous==0.16.0 wcwidth==0.9.2 webob==1.8.11 werkzeug==3.1.9 wheel==0.48.0 pytest==8.3.4 > /tmp/constraints.txt; \
    export PIP_CONSTRAINT=/tmp/constraints.txt; \
    printf '%s\n' fastapi==0.143.2 uvicorn==0.54.0 jinja2==3.1.6 httpx==0.28.1 > /tmp/target-requirements.txt; \
    pip wheel --no-cache-dir -w /opt/wheelhouse pip setuptools wheel pytest==8.3.4; \
    pip wheel --no-cache-dir -w /opt/wheelhouse -r requirements.txt -r test-requirements.txt; \
    pip wheel --no-cache-dir -w /opt/wheelhouse -r /tmp/target-requirements.txt; \
    rm /tmp/target-requirements.txt /tmp/constraints.txt

FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 AS environment
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 \
    PIP_NO_INDEX=1 PIP_FIND_LINKS=/opt/wheelhouse PIP_DISABLE_PIP_VERSION_CHECK=1
RUN printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261101T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261101T000000Z bookworm-updates main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261101T000000Z bookworm-security main' > /tmp/apt-snapshot.list \
    && APT='-o Dir::Etc::SourceList=/tmp/apt-snapshot.list -o Dir::Etc::SourceParts=/dev/null -o Acquire::Retries=5' \
    && apt-get $APT update \
    && apt-get $APT install -y --no-install-recommends git=1:2.39.5-0+deb12u3 curl=7.88.1-10+deb12u15 ca-certificates=20250419~deb12u2 bash=5.2.15-2+b13 procps=2:4.0.2-3 tmux=3.3a-3 libvirt0=9.0.0-4+deb12u2 \
    && rm -rf /var/lib/apt/lists/* /tmp/apt-snapshot.list
COPY --from=wheels /opt/wheelhouse/ /opt/wheelhouse/
COPY --from=source /src/ /workspace/
RUN set -eux; cd /workspace; pip install --no-cache-dir -r requirements.txt -r test-requirements.txt pytest==8.3.4
RUN find /workspace -type f \( -name '*.sh' -o -name 'entrypoint*' \) -exec chmod 755 {} +
# /workspace has no .git, so pbr, the repository's build backend, takes the version from here.
ENV PBR_VERSION=0.0.0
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
