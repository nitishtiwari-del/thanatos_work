# Agent environment for xopt/pydantic-v2 (Harbor 0.24). Harbor builds it because task.toml sets no
# [environment].docker_image. tests/Dockerfile repeats these stages; keep both in sync.
#
# python-pinned profile: every apt package is pinned to an exact version and the Debian package
# index is pointed at a fixed snapshot.debian.org timestamp (20261015T000000Z) so the pinned
# versions stay fetchable for a reproducible build (QC-I3). Every pip dependency is exact-version
# pinned and resolved offline from the wheelhouse. The base image is digest-pinned.

# Starting code: https://github.com/xopt-org/Xopt at the task's base_commit. Only that commit is fetched and .git is dropped
# AFTER asserting HEAD == base_commit, so the reference commit and later history never reach the agent
# and the workspace identity is verifiable (QC-C7 / QC-I6).
FROM python:3.11-slim-bookworm@sha256:f06d01d4ba3f8ad5af45a3ec87df19c1d317d8e8961edc0fabda61811af6f7cf AS source
RUN set -eux; \
    printf 'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261015T000000Z bookworm main\ndeb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261015T000000Z bookworm-security main\ndeb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261015T000000Z bookworm-updates main\n' > /etc/apt/sources.list; \
    rm -f /etc/apt/sources.list.d/debian.sources; \
    apt-get -o Acquire::Check-Valid-Until=false update; \
    apt-get install -y --no-install-recommends 'ca-certificates=20250419~deb12u2' git=1:2.39.5-0+deb12u3; \
    rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/xopt-org/Xopt.git
ARG COMMIT=f545388435ca21d9952802ee3bd175032a09158d
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git /src/.github

# Offline wheelhouse. Both the Pydantic v2 target set and the Pydantic v1 starting set are resolved
# as wheels (their only difference is the pydantic pin) so installs need no compiler or index.
FROM python:3.11-slim-bookworm@sha256:f06d01d4ba3f8ad5af45a3ec87df19c1d317d8e8961edc0fabda61811af6f7cf AS wheels
RUN set -eux; \
    printf 'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261015T000000Z bookworm main\ndeb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261015T000000Z bookworm-security main\ndeb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261015T000000Z bookworm-updates main\n' > /etc/apt/sources.list; \
    rm -f /etc/apt/sources.list.d/debian.sources; \
    apt-get -o Acquire::Check-Valid-Until=false update; \
    apt-get install -y --no-install-recommends build-essential=12.9 'ca-certificates=20250419~deb12u2'; \
    rm -rf /var/lib/apt/lists/*
RUN set -eux; \
    printf '%s\n' annotated-types==0.5.0 asttokens==2.4.0 backcall==0.2.0 botorch==0.9.2 comm==0.1.4 deap==1.4.1 decorator==5.1.1 executing==1.2.0 filelock==3.12.4 gpytorch==1.11 iniconfig==2.0.0 ipython==8.15.0 ipywidgets==8.1.1 jaxtyping==0.2.22 jedi==0.19.0 jinja2==3.1.2 joblib==1.3.2 jupyterlab-widgets==3.0.9 linear-operator==0.5.1 markupsafe==2.1.3 matplotlib-inline==0.1.6 mpmath==1.3.0 multipledispatch==1.0.0 networkx==3.1 numpy==1.26.0 opt-einsum==3.3.0 orjson==3.9.7 packaging==23.1 pandas==2.1.1 parso==0.8.3 pexpect==4.8.0 pickleshare==0.7.5 pluggy==1.3.0 prompt-toolkit==3.0.39 ptyprocess==0.7.0 pure-eval==0.2.2 pydantic==2.3.0 pydantic-core==2.6.3 pygments==2.16.1 pyro-api==0.1.2 pyro-ppl==1.8.6 pytest==7.4.2 pytest-timeout==2.3.1 python-dateutil==2.8.2 pytz==2023.3.post1 pyyaml==6.0.1 scikit-learn==1.3.1 scipy==1.11.2 six==1.16.0 stack-data==0.6.2 sympy==1.12 threadpoolctl==3.2.0 torch==2.0.1 tqdm==4.66.1 traitlets==5.10.0 typeguard==2.13.3 typing-extensions==4.8.0 tzdata==2023.3 wcwidth==0.2.6 widgetsnbextension==4.0.9 > /tmp/target-requirements.txt; \
    printf '%s\n' pydantic==1.10.9 > /tmp/legacy-requirements.txt; \
    pip wheel --no-cache-dir -w /opt/wheelhouse pip==23.1.2 setuptools==68.0.0 wheel==0.40.0; \
    pip wheel --no-cache-dir -w /opt/wheelhouse -r /tmp/target-requirements.txt; \
    pip wheel --no-cache-dir -w /opt/wheelhouse -r /tmp/legacy-requirements.txt; \
    rm /tmp/target-requirements.txt /tmp/legacy-requirements.txt

FROM python:3.11-slim-bookworm@sha256:f06d01d4ba3f8ad5af45a3ec87df19c1d317d8e8961edc0fabda61811af6f7cf AS environment
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 \
    PIP_NO_INDEX=1 PIP_FIND_LINKS=/opt/wheelhouse PIP_DISABLE_PIP_VERSION_CHECK=1
RUN set -eux; \
    printf 'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261015T000000Z bookworm main\ndeb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261015T000000Z bookworm-security main\ndeb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261015T000000Z bookworm-updates main\n' > /etc/apt/sources.list; \
    rm -f /etc/apt/sources.list.d/debian.sources; \
    apt-get -o Acquire::Check-Valid-Until=false update; \
    apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 curl=7.88.1-10+deb12u15 'ca-certificates=20250419~deb12u2' bash=5.2.15-2+b13 procps=2:4.0.2-3 tmux=3.3a-3; \
    rm -rf /var/lib/apt/lists/*
# harbor-rewardkit 0.2.3 needs Python >= 3.12, but the task toolchain is Python 3.11. A digest-pinned
# CPython 3.12 is copied in for the rewardkit venv only (spec.judge.rewardkit_python points at it);
# the workspace and the hidden-test venv keep using the image's Python 3.11 (config.json "python").
COPY --from=python:3.12-slim-bookworm@sha256:6a0e06f5ba0b373d051aabd3fffb9b873f27f9a2a3a14bcbe37dee6f0e3bbc70 /usr/local/bin/python3.12 /usr/local/bin/python3.12
COPY --from=python:3.12-slim-bookworm@sha256:6a0e06f5ba0b373d051aabd3fffb9b873f27f9a2a3a14bcbe37dee6f0e3bbc70 /usr/local/lib/python3.12 /usr/local/lib/python3.12
COPY --from=python:3.12-slim-bookworm@sha256:6a0e06f5ba0b373d051aabd3fffb9b873f27f9a2a3a14bcbe37dee6f0e3bbc70 /usr/local/lib/libpython3.12.so.1.0 /usr/local/lib/libpython3.12.so.1.0
RUN set -eux; ldconfig; python3.12 -c 'import sys; assert sys.version_info[:2]==(3,12), sys.version'
COPY --from=wheels /opt/wheelhouse/ /opt/wheelhouse/
COPY --from=source /src/ /workspace/
# Pin pip/setuptools/wheel first (setuptools<70 so passlib's pkg_resources import keeps working),
# then install the Pydantic v2 runtime closure, all exact-pinned and offline from the wheelhouse.
RUN set -eux; cd /workspace; \
    pip install --no-cache-dir pip==23.1.2 setuptools==68.0.0 wheel==0.40.0; \
    printf '%s\n' annotated-types==0.5.0 asttokens==2.4.0 backcall==0.2.0 botorch==0.9.2 comm==0.1.4 deap==1.4.1 decorator==5.1.1 executing==1.2.0 filelock==3.12.4 gpytorch==1.11 iniconfig==2.0.0 ipython==8.15.0 ipywidgets==8.1.1 jaxtyping==0.2.22 jedi==0.19.0 jinja2==3.1.2 joblib==1.3.2 jupyterlab-widgets==3.0.9 linear-operator==0.5.1 markupsafe==2.1.3 matplotlib-inline==0.1.6 mpmath==1.3.0 multipledispatch==1.0.0 networkx==3.1 numpy==1.26.0 opt-einsum==3.3.0 orjson==3.9.7 packaging==23.1 pandas==2.1.1 parso==0.8.3 pexpect==4.8.0 pickleshare==0.7.5 pluggy==1.3.0 prompt-toolkit==3.0.39 ptyprocess==0.7.0 pure-eval==0.2.2 pydantic==2.3.0 pydantic-core==2.6.3 pygments==2.16.1 pyro-api==0.1.2 pyro-ppl==1.8.6 pytest==7.4.2 python-dateutil==2.8.2 pytz==2023.3.post1 pyyaml==6.0.1 scikit-learn==1.3.1 scipy==1.11.2 six==1.16.0 stack-data==0.6.2 sympy==1.12 threadpoolctl==3.2.0 torch==2.0.1 tqdm==4.66.1 traitlets==5.10.0 typeguard==2.13.3 typing-extensions==4.8.0 tzdata==2023.3 wcwidth==0.2.6 widgetsnbextension==4.0.9 > /tmp/runtime.txt; \
    pip install --no-cache-dir -r /tmp/runtime.txt; \
    rm -f /tmp/runtime.txt
RUN find /workspace -type f \( -name '*.sh' -o -name 'entrypoint*' \) -exec chmod 755 {} +
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]

FROM environment
# Harbor RewardKit in its own venv: exact pin, full dependency closure hash-locked at build time, so
# test.sh runs it with no PyPI access while grading.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_PYTHON_DOWNLOADS=never LITELLM_LOCAL_MODEL_COST_MAP=True
RUN set -eux; mkdir -p /opt/rewardkit; echo 'harbor-rewardkit==0.2.3' | uv pip compile --no-cache --python /usr/local/bin/python3.12 --generate-hashes - -o /opt/rewardkit/requirements.lock; uv venv --python /usr/local/bin/python3.12 /opt/rewardkit/venv; uv pip install --no-cache --python /opt/rewardkit/venv/bin/python --require-hashes -r /opt/rewardkit/requirements.lock; /opt/rewardkit/venv/bin/rewardkit --help >/dev/null
# The original (starting) code for the judge's before/after diff. /workspace is emptied: the delivery
# is uploaded there, and a missing upload must grade as an empty delivery, never as the original code.
RUN cp -a /workspace /opt/original && rm -rf /workspace && mkdir /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
