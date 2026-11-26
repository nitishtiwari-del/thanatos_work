# Agent environment for uksfta/modpack-manager-python-to-rust (Harbor 0.24). Harbor builds it because task.toml sets no
# [environment].docker_image. tests/Dockerfile builds the same toolchain and crate cache for grading; keep both in sync.
#
# The delivery is one Cargo package at the repository root whose binary `uksft-tools` replaces the Python toolbox.
# The image carries the pinned Rust toolchain, a warm CARGO_HOME holding the registry index and every crate version
# the instruction offers, so `cargo build --offline` and `cargo test --offline` work with no network at all, and
# Python 3.12 on PATH (from the same digest-pinned image the original is recorded with), so the original scripts in
# /workspace/tools can be run for comparison. The base images are digest-pinned and every warmed crate carries its
# exact version.

# Starting code: https://github.com/UKSFTA/UKSFTA-Tools at the task's base_commit. Only that commit is fetched and .git is
# dropped, and the Dockerfile asserts rev-parse HEAD == base_commit before dropping it, so the agent's workspace
# identity is verifiable and the reference commit never reaches the agent. .github stays: its workflows are part of
# the repository the migration moves to cargo.
FROM rust:1.99-bookworm@sha256:48b7f435b8fc6378ce43b44f15e3a47fd8919b2825f835c39bd4bd3da50af5b8 AS source
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/UKSFTA/UKSFTA-Tools.git
ARG COMMIT=dfe6541674042c91ffb40a5ea513167a27d57218
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git

# Offline crate cache. The base tree has no Cargo.toml, so the crates the instruction offers are fetched by exact
# version through a throw-away crate. Only $CARGO_HOME leaves this stage, so no source, manifest or lockfile of the
# reference solution is ever in the agent image: the pins travel as literal name and version strings.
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

# python3 for the agent: the digest-pinned Python 3.12 image the original is recorded with.
FROM python:3.12-slim-bookworm@sha256:6a0e06f5ba0b373d051aabd3fffb9b873f27f9a2a3a14bcbe37dee6f0e3bbc70 AS python3-runtime

FROM rust:1.99-bookworm@sha256:48b7f435b8fc6378ce43b44f15e3a47fd8919b2825f835c39bd4bd3da50af5b8 AS environment
ENV DEBIAN_FRONTEND=noninteractive LANG=C.UTF-8 LC_ALL=C.UTF-8 \
    CARGO_HOME=/opt/cargo-home \
    CARGO_NET_OFFLINE=true \
    CARGO_TERM_COLOR=never \
    RUSTUP_TOOLCHAIN=pinned
RUN apt-get update && apt-get install -y --no-install-recommends \
        git curl ca-certificates bash procps tmux pkg-config && rm -rf /var/lib/apt/lists/*
# The image's own toolchain, published under the arch-independent custom name `pinned`, and selected
# through RUSTUP_TOOLCHAIN. Without this, a committed `rust-toolchain.toml` naming a distributable
# channel (`stable`) makes rustup try to sync that channel from static.rust-lang.org, which fails
# with no network. RUSTUP_TOOLCHAIN outranks the toolchain file, so the build stays offline whether
# or not the delivery commits one.
RUN set -eux; \
    TC="$(env -u RUSTUP_TOOLCHAIN rustup show active-toolchain | awk '{print $1}')"; \
    env -u RUSTUP_TOOLCHAIN rustup toolchain link pinned "/usr/local/rustup/toolchains/$TC"; \
    cargo --version; rustc --version
# Python >= 3.12 on PATH (harbor-rewardkit in the verifier requires it), from a digest-pinned image.
# The Rust toolchain lives under /usr/local/rustup and /usr/local/cargo/bin, so overlaying Python's
# /usr/local/bin and /usr/local/lib does not clobber rustc or cargo.
COPY --from=python3-runtime /usr/local/bin/ /usr/local/bin/
COPY --from=python3-runtime /usr/local/lib/ /usr/local/lib/
RUN ldconfig && python3 --version && cargo --version && rustc --version
# A login shell re-reads /etc/profile and would drop the image's PATH, hiding cargo from
# `bash -lc`. Put the toolchain and the offline cache on the login PATH too.
RUN printf 'export PATH=/usr/local/cargo/bin:$PATH\nexport CARGO_HOME=/opt/cargo-home\nexport CARGO_NET_OFFLINE=true\nexport RUSTUP_TOOLCHAIN=pinned\n' > /etc/profile.d/rust.sh \
    && chmod 644 /etc/profile.d/rust.sh \
    && bash -lc 'command -v cargo >/dev/null && cargo --version'
COPY --from=crates /opt/cargo-home/ /opt/cargo-home/
# The agent owns its cache: cargo writes its own lock and metadata files into CARGO_HOME.
RUN chmod -R a+rwX /opt/cargo-home
# The agent runs as uid 1000 (`agent`) and owns the workspace; python3 and the offline cargo work for it.
RUN groupadd --gid 1000 agent \
 && useradd --uid 1000 --gid 1000 --create-home --home-dir /home/agent --shell /bin/bash agent
COPY --from=source --chown=1000:1000 /src/ /workspace/
RUN test -z "$(find /workspace ! -user 1000)" \
 && setpriv --reuid 1000 --regid 1000 --clear-groups env HOME=/home/agent sh -c \
      'cd /workspace && python3 -B tools/manage_mods.py --help > /dev/null && cargo --version > /dev/null' \
 && rm -rf /home/agent/.cache /tmp/* /var/tmp/*
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
