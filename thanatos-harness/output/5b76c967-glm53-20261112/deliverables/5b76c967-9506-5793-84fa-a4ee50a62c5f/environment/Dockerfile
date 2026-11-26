# Starting code: upstream sharkdp/vivid at the task's base_commit. Only that commit is fetched, so later upstream
# history never reaches the agent. Node.js 24 (with npm) comes from the pinned base image; there is no Rust toolchain.
FROM node:24-bookworm@sha256:934240a162082fd8b8a2f90cd5114446443f1eba1c5378f6687167ca405e6584 AS source
ARG REPO=https://github.com/sharkdp/vivid.git
ARG COMMIT=c2a1871ddb52c7882fb2d37739f699135c16796b
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

# Read-only reference: the sources of the crates whose behaviour the original binary shows (versions pinned by its
# Cargo.lock), for reading only. They are fetched here, at image build time, so the task itself runs offline.
FROM rust:1.90-bookworm@sha256:3914072ca0c3b8aad871db9169a651ccfce30cf58303e5d6f2db16d1d8a7e58f AS crates
COPY --from=source /src/ /src/
RUN set -eux; \
    cd /src; \
    cargo vendor --locked /vendor >/dev/null; \
    mkdir -p /opt/vivid-reference/crates; \
    for c in clap:4.6.6 clap_builder:4.6.6 clap_lex:1.1.0 strsim:0.11.1 yaml-rust:0.4.5 linked-hash-map:0.5.6 \
             etcetera:0.11.0; do \
      n="${c%%:*}"; v="${c#*:}"; d="/vendor/$n"; \
      [ -d "$d" ] || d="/vendor/$n-$v"; \
      grep -q "^version = \"$v\"" "$d/Cargo.toml"; \
      cp -a "$d" "/opt/vivid-reference/crates/$n-$v"; \
    done

FROM node:24-bookworm@sha256:934240a162082fd8b8a2f90cd5114446443f1eba1c5378f6687167ca405e6584 AS environment
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 NPM_CONFIG_UPDATE_NOTIFIER=false NPM_CONFIG_FUND=false NPM_CONFIG_AUDIT=false
RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends python3=3.11.2-1+b1 git=1:2.39.5-0+deb12u3 curl=7.88.1-10+deb12u15 ca-certificates=20250419~deb12u2 bash=5.2.15-2+b13 procps=2:4.0.2-3 tmux=3.3a-3 libutempter0=1.2.1-3; \
    rm -rf /var/lib/apt/lists/*
COPY --from=crates /opt/vivid-reference/ /opt/vivid-reference/
COPY --from=source /src/ /workspace/
RUN chmod -R a+rwX /workspace && chmod -R a+rX,go-w /opt/vivid-reference && git config --system --add safe.directory /workspace
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
