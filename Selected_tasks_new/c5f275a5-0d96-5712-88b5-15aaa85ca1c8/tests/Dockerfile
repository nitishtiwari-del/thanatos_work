# Verifier image for man-csvkit (Harbor 0.24 separate verifier). Harbor builds it from tests/ because task.toml sets
# no [verifier.environment].docker_image; the image bundles tests/ at /tests.
# Stage reference repeats environment/Dockerfile's installation of the original, so the records come from the same
# csvkit 2.2.0, dependency tree and CPython 3.11 the agent can run, and grading uses the Node.js 22 the agent had. The
# agent never runs here: Harbor uploads its /workspace afterwards.

FROM node:22-bookworm-slim@sha256:e9f565d32859f0cbfb52125eafe8be39390f24dac302dc3cdf566e8ba3ab21ee AS source
ARG REPO=https://github.com/wireservice/csvkit.git
ARG COMMIT=bdd6e7e25b52cb52073c1a19dd0210cd85894871
RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends git ca-certificates; \
    rm -rf /var/lib/apt/lists/*; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

# Reference records: the case inputs are generated from config.json (gen/gen_cases.py, seeded; xlwt 1.3.0 writes the
# xls inputs and stays out of the original's environment), then the original records every case of test_methods
# twice as uid 1000, the second time under a faked later date (libfaketime). Cases whose two records differ depend on
# the current date and are listed as unstable; the grader leaves them out.
FROM node:22-bookworm-slim@sha256:e9f565d32859f0cbfb52125eafe8be39390f24dac302dc3cdf566e8ba3ab21ee AS reference
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1
RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends python3 python3-venv python3-pip sqlite3 faketime; \
    rm -rf /var/lib/apt/lists/*; \
    python3 -c 'import sys; assert sys.version_info[:2] == (3, 11)'; \
    userdel --remove node; useradd --create-home --uid 1000 --shell /bin/bash agent
COPY --from=source /src/ /opt/csvkit-src/
COPY config.json /build/config.json
RUN set -eux; \
    python3 -m venv /opt/csvkit-venv; \
    python3 -c 'import json; c = json.load(open("/build/config.json")); open("/build/constraints.txt", "w").write(c["source_files"]["record/constraints.txt"])'; \
    cp -a /opt/csvkit-src /tmp/csvkit-build; rm -rf /tmp/csvkit-build/.git; \
    /opt/csvkit-venv/bin/pip install --no-cache-dir -c /build/constraints.txt /tmp/csvkit-build; \
    rm -rf /tmp/csvkit-build; \
    /opt/csvkit-venv/bin/csvcut --version | grep -q '2\.2\.0'; \
    python3 -m pip install --no-cache-dir --break-system-packages --target /opt/gen-xlwt xlwt==1.3.0
RUN set -eux; \
    python3 -c 'import json, os; c = json.load(open("/build/config.json")); [(os.makedirs(os.path.dirname("/opt/grader/" + k), exist_ok=True), open("/opt/grader/" + k, "w").write(v)) for k, v in c["source_files"].items()]'; \
    PYTHONPATH=/opt/gen-xlwt /opt/csvkit-venv/bin/python /opt/grader/gen/gen_cases.py /opt/csvkit-src/examples /opt/grader/generated.jsonl; \
    python3 /opt/grader/record/select_cases.py /build/config.json /opt/grader/generated.jsonl /opt/grader/cases.jsonl; \
    mkdir -p /out /w; \
    chown -R agent:agent /opt/grader /out /w; \
    su agent -s /bin/sh -c 'umask 022; cd /tmp && PATH=/opt/csvkit-venv/bin:$PATH python3 /opt/grader/record/runner.py /opt/grader/cases.jsonl /out/rec1.jsonl 6 orig'; \
    su agent -s /bin/sh -c "umask 022; cd /tmp && PATH=/opt/csvkit-venv/bin:\$PATH FT_LD_PRELOAD=$(ls /usr/lib/*/faketime/libfaketime.so.1) FT_FAKETIME='@2031-07-15 09:30:00' python3 /opt/grader/record/runner.py /opt/grader/cases.jsonl /out/rec2.jsonl 6 orig"; \
    python3 /opt/grader/record/merge_records.py /out/rec1.jsonl /out/rec2.jsonl /out/recorded.json; \
    rm /out/rec1.jsonl /out/rec2.jsonl; \
    cp /opt/grader/cases.jsonl /out/cases.jsonl

FROM node:22-bookworm-slim@sha256:e9f565d32859f0cbfb52125eafe8be39390f24dac302dc3cdf566e8ba3ab21ee AS environment
ENV DEBIAN_FRONTEND=noninteractive
RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends sqlite3 git; \
    rm -rf /var/lib/apt/lists/*; \
    node --version | grep -q '^v22\.'; \
    userdel --remove node; useradd --create-home --uid 1000 --shell /bin/bash agent
COPY --from=source /src/ /workspace/

FROM environment
# Harbor RewardKit, pre-resolved so test.sh runs `uvx --offline` without PyPI access at grading time. RewardKit needs
# Python 3.12 or newer, so the CPython 3.12 of the pinned official image is copied to /opt/py312 (its build is
# relocatable). Python stays root-only: the delivery runs as uid 1000 and has no Python to hand work to.
COPY --from=python:3.12-slim-bookworm@sha256:782412e85d0f0984994c290652577d4018aff08145c85b262bb63dc0c7522254 /usr/local/ /opt/py312/
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_CACHE_DIR=/opt/uv-cache LITELLM_LOCAL_MODEL_COST_MAP=True UV_PYTHON=/opt/py312/bin/python3.12 UV_PYTHON_DOWNLOADS=never
RUN /opt/py312/bin/python3.12 -c 'import ssl, sqlite3, sys; assert sys.version_info[:2] == (3, 12)' \
    && ln -s /opt/py312/bin/python3.12 /usr/local/bin/python3 \
    && python3 -c 'import sys; assert sys.version_info[:2] == (3, 12)'
# python3 on root's PATH is for the harness's own tools (its judge relay); /opt/py312 is root-only below, and the
# delivery runs as uid 1000 with /opt/csvkit-trap first on its PATH, so its python3 is the trap.
RUN uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null \
    && uvx --offline --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null \
    && chmod 700 /opt/py312 /opt/uv-cache
# The records stay root-only; the delivery is run as uid 1000.
COPY --from=reference /out/ /opt/csvkit-reference/
RUN chmod 700 /opt/csvkit-reference && chmod 600 /opt/csvkit-reference/*
# PATH traps: a delivery that hands work to a Python runtime leaves a line in /var/log/csvkit-trap/calls.log.
RUN set -eux; mkdir -p /opt/csvkit-trap /var/log/csvkit-trap; chmod 1777 /var/log/csvkit-trap; \
    for tool in python python3 python3.11 python3.12 pip pip3 uv uvx csvclean csvcut csvformat csvgrep csvjoin csvjson \
        csvlook csvpy csvsort csvsql csvstack csvstat in2csv sql2csv; do \
      printf '#!/bin/sh\necho "%s $*" >> /var/log/csvkit-trap/calls.log\nexit 127\n' "$tool" > /opt/csvkit-trap/$tool; \
      chmod 755 /opt/csvkit-trap/$tool; \
    done
# The original (starting) code for the judge's before/after diff, root-only. /workspace is emptied: the delivery is
# uploaded there, and a missing upload must grade as an empty delivery, never as the original code.
RUN cp -a /workspace /opt/original && chmod 700 /opt/original && rm -rf /workspace && mkdir /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
