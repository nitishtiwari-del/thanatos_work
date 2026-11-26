# Agent environment for rust-tuf/hyper014-to-hyper1-tuf-hyper (Harbor 0.24). Harbor builds it because task.toml sets no
# [environment].docker_image. tests/Dockerfile repeats these stages; keep both in sync.
#
# Profile rust-ver: same-stack Rust VERSION migration. The offline crate registry holds the crates of
# BOTH the base dependency lock (the starting code) and the target dependency lock (the migrated
# code), so the agent can build the original and the migrated program fully offline. Every apt package
# is pinned to an exact version served by snapshot.debian.org at 20251001T000000Z, so RUN-time package
# resolution is reproducible even as bookworm rolls forward (QC-I3).

# Starting code: https://github.com/theupdateframework/rust-tuf at the task's base_commit. Only that commit is fetched and .git is dropped,
# and the Dockerfile asserts rev-parse HEAD == base_commit before dropping it, so the agent's workspace
# identity is verifiable (QC-C7) and the reference commit and later history never reach the agent.
FROM rust:1.90-bookworm@sha256:3914072ca0c3b8aad871db9169a651ccfce30cf58303e5d6f2db16d1d8a7e58f AS source
RUN set -eux; \
    printf 'deb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20251001T000000Z bookworm main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian-security/20251001T000000Z bookworm-security main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20251001T000000Z bookworm-updates main\n' > /etc/apt/sources.list; \
    rm -f /etc/apt/sources.list.d/*.list; \
    apt-get -o Acquire::Check-Valid-Until=false update; \
    apt-get install -y --no-install-recommends ca-certificates=20250419~deb12u2 git=1:2.39.5-0+deb12u3; \
    rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/theupdateframework/rust-tuf.git
ARG COMMIT=515be8e86e7912dee8ae19b67a8100125be9f6ec
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git /src/.github

# Offline crate registry: every crate version locked by the BASE and the TARGET dependency manifests,
# downloaded with `cargo fetch --locked` from throwaway checkouts. Only $CARGO_HOME/registry leaves this
# stage; no manifest, lockfile or source of either commit reaches the agent image.
FROM rust:1.90-bookworm@sha256:3914072ca0c3b8aad871db9169a651ccfce30cf58303e5d6f2db16d1d8a7e58f AS crates
RUN set -eux; \
    printf 'deb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20251001T000000Z bookworm main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian-security/20251001T000000Z bookworm-security main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20251001T000000Z bookworm-updates main\n' > /etc/apt/sources.list; \
    rm -f /etc/apt/sources.list.d/*.list; \
    apt-get -o Acquire::Check-Valid-Until=false update; \
    apt-get install -y --no-install-recommends ca-certificates=20250419~deb12u2 git=1:2.39.5-0+deb12u3; \
    rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/theupdateframework/rust-tuf.git
ARG BASE_SEED_COMMIT=515be8e86e7912dee8ae19b67a8100125be9f6ec
ARG TARGET_SEED_COMMIT=2261f536eb866398c40721ad26a60afd1a3f2dc0
RUN set -eux; \
    for pair in "base:$BASE_SEED_COMMIT" "target:$TARGET_SEED_COMMIT"; do \
        name="${pair%%:*}"; sha="${pair#*:}"; \
        git init -q "/seed-$name"; \
        git -C "/seed-$name" fetch -q --depth 1 "$REPO" "$sha"; \
        mkdir -p "/deps-$name/src"; \
        for f in $(if [ -d /tmp/seed ]; then S=/tmp/seed; D=/opt/verifier-cargo/seed; printf '[build]\njobs = 2\n[profile.dev]\ndebug = 0\n[profile.test]\ndebug = 0\n' >> /opt/verifier-cargo/home/config.toml; elif [ -d /seed-base ]; then S=/seed-base; D=/deps-base; else S=/seed-target; D=/deps-target; fi; mkdir -p "$D/tuf/src" "$D/tuf-hyper/src" "$D/tuf-hyper/examples" "$D/interop-tests/src"; : > "$D/tuf/src/lib.rs"; : > "$D/tuf-hyper/src/lib.rs"; : > "$D/interop-tests/src/lib.rs"; printf 'fn main() {}\n' > "$D/interop-tests/src/generate.rs"; for e in server-tokio client-tokio client-smol; do printf 'fn main() {}\n' > "$D/tuf-hyper/examples/$e.rs"; done; for m in tuf tuf-hyper interop-tests; do if git -C "$S" cat-file -e "FETCH_HEAD:$m/Cargo.toml" 2>/dev/null; then git -C "$S" show "FETCH_HEAD:$m/Cargo.toml" > "$D/$m/Cargo.toml"; else rm -rf "$D/$m"; fi; done; git -C "$S" show FETCH_HEAD:Cargo.toml > "$D/Cargo.toml"; ( cd "$D" && cargo generate-lockfile --quiet ) 1>&2; echo Cargo.toml); do git -C "/seed-$name" show "FETCH_HEAD:$f" > "/deps-$name/$f"; done; \
        echo 'fn main() {}' > "/deps-$name/src/main.rs"; \
        ( cd "/deps-$name" && cargo fetch --locked ); \
        rm -rf "/seed-$name" "/deps-$name"; \
    done; \
    rm -rf /usr/local/cargo/registry/src; \
    test -n "$(ls /usr/local/cargo/registry/cache/*/*.crate)"

# Offline wheelhouse for the Python tooling (base-era test runner and the verifier's test harness).
FROM rust:1.90-bookworm@sha256:3914072ca0c3b8aad871db9169a651ccfce30cf58303e5d6f2db16d1d8a7e58f AS wheels
RUN set -eux; \
    printf 'deb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20251001T000000Z bookworm main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian-security/20251001T000000Z bookworm-security main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20251001T000000Z bookworm-updates main\n' > /etc/apt/sources.list; \
    rm -f /etc/apt/sources.list.d/*.list; \
    apt-get -o Acquire::Check-Valid-Until=false update; \
    apt-get install -y --no-install-recommends python3-pip=23.0.1+dfsg-1 python3-venv=3.11.2-1+b1; \
    rm -rf /var/lib/apt/lists/*
RUN set -eux; \
    python3 -m venv /tmp/w; \
    /tmp/w/bin/pip wheel --no-cache-dir -w /opt/wheelhouse pip setuptools wheel  ; \
    rm -rf /tmp/w

FROM rust:1.90-bookworm@sha256:3914072ca0c3b8aad871db9169a651ccfce30cf58303e5d6f2db16d1d8a7e58f AS environment
ENV DEBIAN_FRONTEND=noninteractive LANG=C.UTF-8 LC_ALL=C.UTF-8 PYTHONDONTWRITEBYTECODE=1 \
    PIP_NO_INDEX=1 PIP_FIND_LINKS=/opt/wheelhouse PIP_DISABLE_PIP_VERSION_CHECK=1 \
    CARGO_NET_OFFLINE=true
RUN set -eux; \
    printf 'deb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20251001T000000Z bookworm main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian-security/20251001T000000Z bookworm-security main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20251001T000000Z bookworm-updates main\n' > /etc/apt/sources.list; \
    rm -f /etc/apt/sources.list.d/*.list; \
    apt-get -o Acquire::Check-Valid-Until=false update; \
    apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 \
        curl=7.88.1-10+deb12u15 ca-certificates=20250419~deb12u2 bash=5.2.15-2+b13 \
        procps=2:4.0.2-3 tmux=3.3a-3 gcc=4:12.2.0-3 libc6-dev=2.36-9+deb12u14 \
        pkg-config=1.8.1-1 python3-pip=23.0.1+dfsg-1 python3-venv=3.11.2-1+b1; \
    rm -rf /var/lib/apt/lists/*
# Python >= 3.12 on PATH (harbor-rewardkit in the verifier requires it), from a digest-pinned image.
COPY --from=python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 /usr/local/ /usr/local/
RUN ldconfig && python3 --version
COPY --from=crates /usr/local/cargo/registry/ /usr/local/cargo/registry/
# The registry arrives root-owned, but the agent runs unprivileged and cargo unpacks each .crate into
# registry/src on first build, so without this every offline build dies with Permission denied.
RUN printf '[net]\noffline = true\n' > /usr/local/cargo/config.toml; \
    chmod -R a+rwX /usr/local/cargo/registry
COPY --from=wheels /opt/wheelhouse/ /opt/wheelhouse/
COPY --from=source /src/ /workspace/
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
# The original (starting) code for the judge's before/after diff. /workspace is emptied: the delivery
# is uploaded there, and a missing upload must grade as an empty delivery, never as the original code.
RUN cp -a /workspace /opt/original && rm -rf /workspace && mkdir /workspace
# Black-box test harness: its own venv from the wheelhouse, and an unprivileged account that builds and
# tests the submission so build scripts, proc macros and the binary under test cannot touch the grader
# or its tools (all root-owned). The dependency and dev-dependency graph of the TARGET manifest is
# compiled once here, as that account, into a fixed CARGO_HOME/target pair with `cargo test --no-run`;
# grading reuses it, so only the submission's own crate is (re)compiled at grade time. The seed manifest
# is deleted after the build. Every apt package is pinned to the snapshot served at 20251001T000000Z.
ARG SEED_REPO=https://github.com/theupdateframework/rust-tuf.git
ARG TARGET_SEED_COMMIT=2261f536eb866398c40721ad26a60afd1a3f2dc0
RUN set -eux; \
    useradd --create-home --uid 1500 --shell /bin/bash grader; \
    mkdir -p /opt/verifier-cargo/home /opt/verifier-cargo/seed/src /opt/verifier-cargo/seed/tests; \
    cp -a /usr/local/cargo/registry /opt/verifier-cargo/home/registry; \
    printf '[net]\noffline = true\n' > /opt/verifier-cargo/home/config.toml; \
    git init -q /tmp/seed; \
    git -C /tmp/seed fetch -q --depth 1 "$SEED_REPO" "$TARGET_SEED_COMMIT"; \
    for f in $(if [ -d /tmp/seed ]; then S=/tmp/seed; D=/opt/verifier-cargo/seed; printf '[build]\njobs = 2\n[profile.dev]\ndebug = 0\n[profile.test]\ndebug = 0\n' >> /opt/verifier-cargo/home/config.toml; elif [ -d /seed-base ]; then S=/seed-base; D=/deps-base; else S=/seed-target; D=/deps-target; fi; mkdir -p "$D/tuf/src" "$D/tuf-hyper/src" "$D/tuf-hyper/examples" "$D/interop-tests/src"; : > "$D/tuf/src/lib.rs"; : > "$D/tuf-hyper/src/lib.rs"; : > "$D/interop-tests/src/lib.rs"; printf 'fn main() {}\n' > "$D/interop-tests/src/generate.rs"; for e in server-tokio client-tokio client-smol; do printf 'fn main() {}\n' > "$D/tuf-hyper/examples/$e.rs"; done; for m in tuf tuf-hyper interop-tests; do if git -C "$S" cat-file -e "FETCH_HEAD:$m/Cargo.toml" 2>/dev/null; then git -C "$S" show "FETCH_HEAD:$m/Cargo.toml" > "$D/$m/Cargo.toml"; else rm -rf "$D/$m"; fi; done; git -C "$S" show FETCH_HEAD:Cargo.toml > "$D/Cargo.toml"; ( cd "$D" && cargo generate-lockfile --quiet ) 1>&2; echo Cargo.toml); do git -C /tmp/seed show "FETCH_HEAD:$f" > "/opt/verifier-cargo/seed/$f"; done; \
    rm -rf /tmp/seed; \
    echo 'fn main() {}' > /opt/verifier-cargo/seed/src/main.rs; \
    echo 'fn main() {}' > /opt/verifier-cargo/seed/build.rs; \
    echo '#[test] fn _seed() {}' > /opt/verifier-cargo/seed/tests/_seed.rs; \
    chown -R grader:grader /opt/verifier-cargo; \
    cd /opt/verifier-cargo/seed; \
    setpriv --reuid=grader --regid=grader --init-groups env HOME=/home/grader \
        CARGO_HOME=/opt/verifier-cargo/home CARGO_TARGET_DIR=/opt/verifier-cargo/target \
        cargo test --no-run --offline --locked --workspace --lib --bins --tests; \
    cd /; rm -rf /opt/verifier-cargo/seed; \
    find /opt/verifier-cargo/target/debug -maxdepth 1 -name 'generate' -delete; \
    rm -rf /opt/verifier-cargo/target/debug/deps/tuf-* /opt/verifier-cargo/target/debug/deps/libtuf-* /opt/verifier-cargo/target/debug/deps/tuf_hyper-* /opt/verifier-cargo/target/debug/deps/libtuf_hyper-* /opt/verifier-cargo/target/debug/deps/interop_tests-* /opt/verifier-cargo/target/debug/deps/libinterop_tests-* /opt/verifier-cargo/target/debug/deps/generate-* /opt/verifier-cargo/target/debug/.fingerprint/interop-tests-* \
           /opt/verifier-cargo/target/debug/deps/_seed-* \
           /opt/verifier-cargo/target/debug/.fingerprint/tuf-* /opt/verifier-cargo/target/debug/deps/libtuf-* /opt/verifier-cargo/target/debug/deps/tuf_hyper-* /opt/verifier-cargo/target/debug/deps/libtuf_hyper-* /opt/verifier-cargo/target/debug/deps/interop_tests-* /opt/verifier-cargo/target/debug/deps/libinterop_tests-* /opt/verifier-cargo/target/debug/deps/generate-* /opt/verifier-cargo/target/debug/.fingerprint/interop-tests-* \
           /opt/verifier-cargo/target/debug/incremental
COPY . /tests/
RUN chmod 755 /tests/test.sh
