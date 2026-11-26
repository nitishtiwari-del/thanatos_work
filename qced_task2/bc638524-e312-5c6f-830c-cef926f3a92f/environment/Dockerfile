# Agent environment for sharkdp/fd-clap3-to-clap4 (Harbor 0.24). Harbor builds it because task.toml sets no
# [environment].docker_image. tests/Dockerfile repeats these stages; keep both in sync.
#
# Profile rust-ver: same-stack Rust VERSION migration. The offline crate registry holds the crates of
# BOTH the base dependency lock (the starting code) and the target dependency lock (the migrated
# code), so the agent can build the original and the migrated program fully offline. Every apt package
# is pinned to an exact version served by snapshot.debian.org at 20250915T000000Z, so RUN-time package
# resolution is reproducible even as bookworm rolls forward (QC-I3).

# Starting code: https://github.com/sharkdp/fd at the task's base_commit. Only that commit is fetched and .git is dropped,
# and the Dockerfile asserts rev-parse HEAD == base_commit before dropping it, so the agent's workspace
# identity is verifiable (QC-C7) and the reference commit and later history never reach the agent.
FROM rust:1.70-bookworm@sha256:69cfa6c3ee75f81e63164fe645d0484c9456b99fafb36d878d4e1d863cdca2ba AS source
RUN set -eux; \
    printf 'deb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20250915T000000Z bookworm main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian-security/20250915T000000Z bookworm-security main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20250915T000000Z bookworm-updates main\n' > /etc/apt/sources.list; \
    rm -f /etc/apt/sources.list.d/*.list; \
    apt-get -o Acquire::Check-Valid-Until=false update; \
    apt-get install -y --no-install-recommends ca-certificates=20250419~deb12u2 git=1:2.39.5-0+deb12u3; \
    rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/sharkdp/fd.git
ARG COMMIT=c6f9595a02750c4015df1781d313c80630608cfb
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git /src/.github

# Offline crate registry: every crate version locked by the BASE and the TARGET dependency manifests,
# downloaded with `cargo fetch --locked` from throwaway checkouts. Only $CARGO_HOME/registry leaves this
# stage; no manifest, lockfile or source of either commit reaches the agent image.
FROM rust:1.70-bookworm@sha256:69cfa6c3ee75f81e63164fe645d0484c9456b99fafb36d878d4e1d863cdca2ba AS crates
RUN set -eux; \
    printf 'deb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20250915T000000Z bookworm main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian-security/20250915T000000Z bookworm-security main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20250915T000000Z bookworm-updates main\n' > /etc/apt/sources.list; \
    rm -f /etc/apt/sources.list.d/*.list; \
    apt-get -o Acquire::Check-Valid-Until=false update; \
    apt-get install -y --no-install-recommends ca-certificates=20250419~deb12u2 git=1:2.39.5-0+deb12u3; \
    rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/sharkdp/fd.git
ARG BASE_SEED_COMMIT=c6f9595a02750c4015df1781d313c80630608cfb
ARG TARGET_SEED_COMMIT=13a47c3a2cc3742f0e3ebea4ea9212a1c6b6aa90
RUN set -eux; \
    for pair in "base:$BASE_SEED_COMMIT" "target:$TARGET_SEED_COMMIT"; do \
        name="${pair%%:*}"; sha="${pair#*:}"; \
        git init -q "/seed-$name"; \
        git -C "/seed-$name" fetch -q --depth 1 "$REPO" "$sha"; \
        mkdir -p "/deps-$name/src"; \
        for f in Cargo.toml Cargo.lock; do git -C "/seed-$name" show "FETCH_HEAD:$f" > "/deps-$name/$f"; done; \
        echo 'fn main() {}' > "/deps-$name/src/main.rs"; \
        ( cd "/deps-$name" && cargo fetch --locked ); \
        rm -rf "/seed-$name" "/deps-$name"; \
    done; \
    rm -rf /usr/local/cargo/registry/src; \
    test -n "$(ls /usr/local/cargo/registry/cache/*/*.crate)"

# Offline wheelhouse for the Python tooling (base-era test runner and the verifier's test harness).
FROM rust:1.70-bookworm@sha256:69cfa6c3ee75f81e63164fe645d0484c9456b99fafb36d878d4e1d863cdca2ba AS wheels
RUN set -eux; \
    printf 'deb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20250915T000000Z bookworm main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian-security/20250915T000000Z bookworm-security main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20250915T000000Z bookworm-updates main\n' > /etc/apt/sources.list; \
    rm -f /etc/apt/sources.list.d/*.list; \
    apt-get -o Acquire::Check-Valid-Until=false update; \
    apt-get install -y --no-install-recommends python3-pip=23.0.1+dfsg-1 python3-venv=3.11.2-1+b1; \
    rm -rf /var/lib/apt/lists/*
RUN set -eux; \
    python3 -m venv /tmp/w; \
    /tmp/w/bin/pip wheel --no-cache-dir -w /opt/wheelhouse pip setuptools wheel  ; \
    rm -rf /tmp/w

FROM rust:1.70-bookworm@sha256:69cfa6c3ee75f81e63164fe645d0484c9456b99fafb36d878d4e1d863cdca2ba AS environment
ENV DEBIAN_FRONTEND=noninteractive LANG=C.UTF-8 LC_ALL=C.UTF-8 PYTHONDONTWRITEBYTECODE=1 \
    PIP_NO_INDEX=1 PIP_FIND_LINKS=/opt/wheelhouse PIP_DISABLE_PIP_VERSION_CHECK=1 \
    CARGO_NET_OFFLINE=true
RUN set -eux; \
    printf 'deb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20250915T000000Z bookworm main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian-security/20250915T000000Z bookworm-security main\ndeb [check-valid-until=no] https://snapshot.debian.org/archive/debian/20250915T000000Z bookworm-updates main\n' > /etc/apt/sources.list; \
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
# The crates stage drops registry/src to shrink the image, so cargo re-extracts every .crate from
# registry/cache on the first build. COPY lands the tree root-owned 0755, but the agent runs
# unprivileged, so that first extraction would fail with EACCES and no offline build could ever work.
RUN printf '[net]\noffline = true\n' > /usr/local/cargo/config.toml; \
    chmod -R a+rwX /usr/local/cargo
COPY --from=wheels /opt/wheelhouse/ /opt/wheelhouse/
COPY --from=source /src/ /workspace/
RUN find /workspace -type f \( -name '*.sh' -o -name 'entrypoint*' \) -exec chmod 755 {} +
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
