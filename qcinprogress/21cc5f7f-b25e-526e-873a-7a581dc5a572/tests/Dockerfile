# Verifier image for sharkdp/pastel-rust-to-javascript (Harbor 0.24 separate verifier). Harbor builds it from tests/ because task.toml sets
# no [verifier.environment].docker_image; the image bundles tests/ at /tests. The source and original stages repeat
# environment/Dockerfile, so this image builds from public sources alone; keep them in sync. The agent never runs here:
# Harbor uploads the agent's /workspace after the agent finishes ([[artifacts]]).

FROM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS source
ARG REPO=https://github.com/sharkdp/pastel.git
ARG COMMIT=5e9f9c01fe167f59ecc0888975c7ddc095816ca2
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 --no-tags "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

# The original, runnable offline: the pastel binary built at the base commit from its own lockfile. Only the binary
# leaves this stage, and it is recorded and deleted below.
FROM public.ecr.aws/docker/library/rust:1.88-bookworm@sha256:af306cfa71d987911a781c37b59d7d67d934f49684058f96cf72079c3626bfe0 AS original
COPY --from=source /src/ /build/pastel/
RUN set -eux; \
    cd /build/pastel; \
    cargo build --release --locked; \
    install -D -m 755 target/release/pastel /opt/reference/bin/pastel; \
    test "$(/opt/reference/bin/pastel --version)" = 'pastel 0.12.0'

FROM public.ecr.aws/docker/library/node:22.20.0-bookworm@sha256:915acd9e9b885ead0c620e27e37c81b74c226e0e1c8177f37a60217b6eabb0d7
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
COPY --from=original /opt/reference /opt/pastel-reference
# Harbor RewardKit, hash-locked and installed into /opt/rewardkit, so test.sh runs it without PyPI access at grading time.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
# RewardKit needs Python 3.12; the base image has 3.11, so uv installs a pinned 3.12 once, at build time.
ENV UV_PYTHON_INSTALL_DIR=/opt/uv-python LITELLM_LOCAL_MODEL_COST_MAP=True
RUN set -eux; \
    uv python install 3.12.12; \
    mkdir -p /opt/rewardkit; \
    echo 'harbor-rewardkit==0.2.3' \
      | uv pip compile --no-cache --python 3.12.12 --generate-hashes - -o /opt/rewardkit/requirements.lock; \
    uv venv --python 3.12.12 /opt/rewardkit/venv; \
    uv pip install --no-cache --python /opt/rewardkit/venv/bin/python --require-hashes -r /opt/rewardkit/requirements.lock; \
    /opt/rewardkit/venv/bin/rewardkit --help >/dev/null; \
    chmod -R a+rX /opt/uv-python /opt/rewardkit
ENV UV_PYTHON_DOWNLOADS=never
# Delivered code runs as this unprivileged user; it cannot read the recordings.
RUN set -eux; \
    useradd -m -u 1001 grader; \
    mkdir /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
# Record the original over the corpus, then delete it: nothing at grading time can run the original. Rust command names
# and the original's name are traps that record each call in /var/lib/rust-trap: /opt/rust-trap/bin (first on the PATH
# of the delivered cases), and the path the task image had for the original. `! cmd` alone never stops a `set -e`
# script, hence the `|| exit 1`.
RUN set -eux; \
    python3 -I /tests/test_outputs.py --record; \
    rm -rf /opt/pastel-reference; \
    ! command -v cargo || exit 1; \
    ! command -v pastel || exit 1; \
    mkdir -p /var/lib/rust-trap /opt/rust-trap/bin /opt/reference/bin; \
    chmod 1733 /var/lib/rust-trap; \
    for n in cargo rustc rustup rustfmt rustdoc clippy-driver pastel; do \
      printf '#!/bin/sh\n: > "/var/lib/rust-trap/$(id -u).$$.%s"\necho "%s: not available to the delivery" >&2\nexit 127\n' "$n" "$n" \
        > "/opt/rust-trap/bin/$n"; \
      chmod 755 "/opt/rust-trap/bin/$n"; \
    done; \
    cp /opt/rust-trap/bin/pastel /opt/reference/bin/pastel; \
    test "$(runuser -u grader -- sh -c 'PATH=/opt/rust-trap/bin:/usr/local/bin:/usr/bin:/bin cargo --version 2>/dev/null; echo $?')" = 127; \
    test "$(runuser -u grader -- sh -c '/opt/reference/bin/pastel --version </dev/null 2>/dev/null; echo $?')" = 127; \
    test "$(ls /var/lib/rust-trap | wc -l)" = 2; \
    test "$(runuser -u grader -- node --version)" = v22.20.0; \
    rm -f /var/lib/rust-trap/*
WORKDIR /tests
ENTRYPOINT []
CMD ["bash"]
