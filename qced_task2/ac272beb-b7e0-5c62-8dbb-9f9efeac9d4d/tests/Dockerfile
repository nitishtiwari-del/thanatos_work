# Verifier image for the UKSFTA-Tools Python to Rust migration (Harbor 0.24 separate verifier); it bundles tests/ at
# /tests. Grading is differential: while this image is built, the original scripts (tools/*.py at the base commit) run
# on Python 3.12 from python:3.12-slim-bookworm, as uid 1000 with no network, over every corpus case of config.json
# (grader/record.py), and each case's exit status, standard output, standard error and tree change set are kept in
# /opt/expected.json, readable by root only. At grading time the delivered `uksft-tools` binary is built offline and
# run as the unprivileged user `grader` (uid 1000) in the same case folders, on the same base image. The original
# scripts are readable by root only and no Python interpreter can be run by uid 1000; Python command names on the
# delivery's PATH are traps that record each call. The agent never runs here: Harbor uploads the agent's /workspace
# afterwards.
ARG BASE_SHA=dfe6541674042c91ffb40a5ea513167a27d57218
ARG BASE_TREE=c81e3a78034f629d92a8f554f3e4b115f2546ffc
ARG CANONICAL_REPO_URL=https://github.com/UKSFTA/UKSFTA-Tools

FROM --platform=$BUILDPLATFORM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS fetch
ARG BASE_SHA
ARG BASE_TREE
ARG CANONICAL_REPO_URL
SHELL ["/bin/sh", "-o", "pipefail", "-c"]
WORKDIR /src
RUN git init -q . \
 && git fetch --depth=1 --no-tags "$CANONICAL_REPO_URL" "$BASE_SHA" \
 && test "$(git rev-parse FETCH_HEAD)" = "$BASE_SHA" \
 && test "$(git rev-parse 'FETCH_HEAD^{tree}')" = "$BASE_TREE" \
 && mkdir -p /out/repo \
 && git -c core.autocrlf=false archive --format=tar FETCH_HEAD | tar -xf - -C /out/repo

# The runtime both sides run on: the digest-pinned Python 3.12 image, with git (the changelog cases read git history)
# and procps from a dated Debian snapshot.
FROM python:3.12-slim-bookworm@sha256:6a0e06f5ba0b373d051aabd3fffb9b873f27f9a2a3a14bcbe37dee6f0e3bbc70 AS runtime
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 LANG=C.UTF-8
RUN rm -f /etc/apt/sources.list.d/* \
 && printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261015T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261015T000000Z bookworm-security main' \
      > /etc/apt/sources.list \
 && apt-get update \
 && apt-get install -y --no-install-recommends git procps \
 && rm -rf /var/lib/apt/lists/* \
 && git --version && python3 --version

# The oracle: the original scripts at the base commit, run by grader/record.py (config.json source_files) as uid 1000
# (setpriv to the recorder account) with the network disabled. Each case gets the repository's data files (config.json toolbox_paths) as its toolbox
# root and the original tools/*.py beside them.
FROM runtime AS recorder
COPY --from=fetch /out/repo/ /opt/original/
COPY config.json /grader/config.json
RUN python3 -I -c 'import json, pathlib, shutil; c = json.load(open("/grader/config.json")); [(pathlib.Path("/grader", p).parent.mkdir(parents=True, exist_ok=True), pathlib.Path("/grader", p).write_text(s)) for p, s in c["source_files"].items()]; [shutil.copytree(pathlib.Path("/opt/original", p), pathlib.Path("/opt/toolbox-data", p)) if pathlib.Path("/opt/original", p).is_dir() else (pathlib.Path("/opt/toolbox-data", p).parent.mkdir(parents=True, exist_ok=True), shutil.copy2(pathlib.Path("/opt/original", p), pathlib.Path("/opt/toolbox-data", p))) for p in c["toolbox_paths"]]' \
 && useradd --uid 1000 --create-home --shell /bin/bash recorder \
 && mkdir /rec && chown recorder:recorder /rec && chmod -R a+rX /grader /opt/original /opt/toolbox-data
RUN --network=none setpriv --reuid=recorder --regid=recorder --clear-groups -- env HOME=/home/recorder \
      python3 -I /grader/grader/record.py /grader/corpus/cases.json /opt/original/tools /opt/toolbox-data \
      /tmp/cases /rec/expected.json

# The Rust toolchain of the agent image, published under the arch-independent name `pinned`.
FROM rust:1.99-bookworm@sha256:48b7f435b8fc6378ce43b44f15e3a47fd8919b2825f835c39bd4bd3da50af5b8 AS rust
RUN set -eux; \
    TC="$(rustup show active-toolchain | awk '{print $1}')"; \
    rustup toolchain link pinned "/usr/local/rustup/toolchains/$TC"; \
    RUSTUP_TOOLCHAIN=pinned cargo --version

# The offline crate cache, built exactly as environment/Dockerfile builds it.
FROM rust:1.99-bookworm@sha256:48b7f435b8fc6378ce43b44f15e3a47fd8919b2825f835c39bd4bd3da50af5b8 AS crates
ENV CARGO_HOME=/opt/cargo-home CARGO_NET_RETRY=5
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git && rm -rf /var/lib/apt/lists/*
RUN set -eux; \
    mkdir -p /pins/src; \
    cd /pins; \
    printf '[package]\nname = "target-pins"\nversion = "0.0.0"\nedition = "2021"\n\n[dependencies]\n' > Cargo.toml; \
    printf '%s' 'YWRsZXIyID0gIj0yLjAuMSIKYWhvLWNvcmFzaWNrID0gIj0xLjEuNSIKYW5zdHJlYW0gPSAiPTEuMC4wIgphbnN0eWxlID0gIj0xLjAuMTQiCmFuc3R5bGUtcGFyc2UgPSAiPTEuMC4wIgphbnN0eWxlLXF1ZXJ5ID0gIj0xLjEuNSIKYW5zdHlsZS13aW5jb24gPSAiPTMuMC4xMSIKYml0LXNldCA9ICI9MC41LjMiCmJpdC12ZWMgPSAiPTAuNi4zIgpjZmctaWYgPSAiPTEuMC40IgpjbGFwID0geyBwYWNrYWdlID0gImNsYXAiLCB2ZXJzaW9uID0gIj00LjYuNiIsIGZlYXR1cmVzID0gWyJkZXJpdmUiXSB9CmNsYXBfYnVpbGRlciA9ICI9NC42LjYiCmNsYXBfZGVyaXZlID0gIj00LjYuNCIKY2xhcF9sZXggPSAiPTEuMS4wIgpjb2xvcmNob2ljZSA9ICI9MS4wLjUiCmRpcnMgPSAiPTYuMC4wIgpkaXJzLXN5cyA9ICI9MC41LjAiCmZhbmN5LXJlZ2V4ID0gIj0wLjEyLjAiCmdldHJhbmRvbSA9ICI9MC4yLjE3IgpoZWNrID0gIj0wLjUuMCIKaXNfdGVybWluYWxfcG9seWZpbGwgPSAiPTEuNzAuMiIKaXRvYSA9ICI9MS4wLjE4IgpsaWJjID0gIj0wLjIuMTg5IgpsaWJyZWRveCA9ICI9MC4xLjIzIgptZW1jaHIgPSAiPTIuOC4zIgptaW5pel9veGlkZSA9ICI9MC44LjkiCm9uY2VfY2VsbF9wb2x5ZmlsbCA9ICI9MS43MC4yIgpvcHRpb24tZXh0ID0gIj0wLjIuMCIKcHJvYy1tYWNybzIgPSAiPTEuMC4xMDciCnF1b3RlID0gIj0xLjAuNDciCnJlZG94X3VzZXJzID0gIj0wLjUuMiIKcmVnZXggPSAiPTEuMTMuMSIKcmVnZXgtYXV0b21hdGEgPSAiPTAuNC4xOCIKcmVnZXgtc3ludGF4ID0gIj0wLjguMTEiCnNhbWUtZmlsZSA9ICI9MS4wLjYiCnNlcmRlID0geyBwYWNrYWdlID0gInNlcmRlIiwgdmVyc2lvbiA9ICI9MS4wLjIyOSIsIGZlYXR1cmVzID0gWyJkZXJpdmUiXSB9CnNlcmRlX2NvcmUgPSAiPTEuMC4yMjkiCnNlcmRlX2Rlcml2ZSA9ICI9MS4wLjIyOSIKc2VyZGVfanNvbiA9ICI9MS4wLjE1MSIKc3Ryc2ltID0gIj0wLjExLjEiCnN5biA9ICI9My4wLjUiCnRoaXNlcnJvciA9ICI9Mi4wLjIwIgp0aGlzZXJyb3ItaW1wbCA9ICI9Mi4wLjIwIgp1bmljb2RlLWlkZW50ID0gIj0xLjAuMjQiCnV0ZjhwYXJzZSA9ICI9MC4yLjIiCndhbGtkaXIgPSAiPTIuNS4wIgp3YXNpID0gIj0wLjExLjErd2FzaS1zbmFwc2hvdC1wcmV2aWV3MSIKd2luYXBpLXV0aWwgPSAiPTAuMS4xMSIKd2luZG93cy1saW5rID0gIj0wLjIuMSIKd2luZG93cy1zeXMgPSAiPTAuNjEuMiIKem1paiA9ICI9MS4wLjIzIgo=' | base64 -d >> Cargo.toml; \
    : > src/lib.rs; \
    cat Cargo.toml; \
    cargo fetch; \
    cd /; rm -rf /pins; \
    test -d /opt/cargo-home/registry/cache

FROM runtime
# A C toolchain for rustc to link with, from the same Debian snapshot.
RUN apt-get update \
 && apt-get install -y --no-install-recommends gcc libc6-dev \
 && rm -rf /var/lib/apt/lists/*
COPY --from=rust /usr/local/rustup /usr/local/rustup
COPY --from=rust /usr/local/cargo /usr/local/cargo
ENV RUSTUP_HOME=/usr/local/rustup PATH=/usr/local/cargo/bin:$PATH
COPY --from=crates /opt/cargo-home/ /opt/verifier-rust/cargo-home/
COPY --from=recorder /rec/expected.json /opt/expected.json
COPY --from=recorder /opt/toolbox-data/ /opt/toolbox-data/
# The delivered build and binary run as `grader` (uid 1000) with its own copy of the crate cache; the recordings and
# /tests stay root-only. Python command names are traps on the delivery's PATH that record each call in
# /var/lib/python-trap, and the interpreter itself can be run by root only (the grading scripts), never by uid 1000.
RUN useradd --uid 1000 --create-home --shell /bin/bash grader \
 && chown -R grader:grader /opt/verifier-rust \
 && chmod -R a+rX /usr/local/rustup /usr/local/cargo /opt/toolbox-data \
 && chown root:root /opt/expected.json && chmod 600 /opt/expected.json \
 && mkdir -p /var/lib/python-trap /opt/python-trap/bin && chmod 1733 /var/lib/python-trap \
 && for n in python python3 python3.12 pip pip3 pip3.12 pydoc3 idle3; do \
      printf '#!/bin/sh\n: > "/var/lib/python-trap/$(id -u).$$.%s"\necho "%s: Python is not available to the delivery" >&2\nexit 127\n' "$n" "$n" > "/opt/python-trap/bin/$n" \
      && chmod 755 "/opt/python-trap/bin/$n"; \
    done \
 && chmod 700 /usr/local/bin/python3.12 \
 && setpriv --reuid=grader --regid=grader --clear-groups -- env HOME=/home/grader RUSTUP_HOME=/usr/local/rustup \
      RUSTUP_TOOLCHAIN=pinned CARGO_HOME=/opt/verifier-rust/cargo-home PATH=/usr/local/cargo/bin:/usr/bin:/bin \
      cargo --version
RUN python3 -I -c 'import os, pwd, sys; u = pwd.getpwnam("grader"); pid = os.fork(); pid or (os.setgroups([]), os.setgid(u.pw_gid), os.setuid(u.pw_uid), os.execv("/usr/local/bin/python3", ["python3", "-c", "pass"])); sys.exit("python3 must not run as uid 1000" if os.waitpid(pid, 0)[1] == 0 else 0)'
RUN find / -xdev -type f -perm /6000 -exec chmod a-s {} +
# Harbor RewardKit, pre-resolved so test.sh runs `uvx --offline` without PyPI access at grading time.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_CACHE_DIR=/opt/uv-cache UV_PYTHON_DOWNLOADS=never UV_PYTHON=python3 LITELLM_LOCAL_MODEL_COST_MAP=True
RUN uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null
# The original repository at the base commit: the original side of the judge's before/after diff, readable by root
# only. /workspace is emptied: the delivery is uploaded there, and a missing upload must grade as an empty delivery.
COPY --from=fetch /out/repo/ /opt/original/
RUN chmod -R go-rwx /opt/original && mkdir -p /workspace
COPY . /tests/
RUN chmod 700 /tests && chmod 755 /tests/test.sh
WORKDIR /tests
CMD ["/bin/bash"]
