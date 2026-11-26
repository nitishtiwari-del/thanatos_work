# Agent image for man-jhiccup: upstream jHiccup (Java) at the task's base_commit in /workspace, Node.js 22, an
# offline npm cache, and the HdrHistogram 2.1.12 Java sources the original build bundles (read only). No JDK.
FROM node:22-bookworm@sha256:0557ac14e0d45d02ed563067b82856ca5e7aa3437fa28d98d4350ea9c3d9494a AS source
ARG REPO=https://github.com/giltene/jHiccup.git
ARG COMMIT=d2e18b8e9f42c60e67633bf7fc00b91cd321136b
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    git -C /src -c gc.reflogExpire=now reflog expire --all; \
    test -z "$(git -C /src status --porcelain)"

# HdrHistogram 2.1.12 sources (CC0 / BSD 2-Clause), the version pom.xml shades into jHiccup.jar.
FROM node:22-bookworm@sha256:0557ac14e0d45d02ed563067b82856ca5e7aa3437fa28d98d4350ea9c3d9494a AS hdrhistogram
RUN set -eux; \
    curl -fsSL -o /tmp/hdr.jar https://repo1.maven.org/maven2/org/hdrhistogram/HdrHistogram/2.1.12/HdrHistogram-2.1.12-sources.jar; \
    echo "694ba8e66af54ae338a36eef6d1e0bbbeb85f6773965841dd449f669643ae8ba  /tmp/hdr.jar" | sha256sum -c -; \
    mkdir -p /opt/hdrhistogram-2.1.12; \
    cd /opt/hdrhistogram-2.1.12 && python3 -m zipfile -e /tmp/hdr.jar . && rm -rf META-INF

# The npm packages available offline (exact versions, integrity checked by npm).
FROM node:22-bookworm@sha256:0557ac14e0d45d02ed563067b82856ca5e7aa3437fa28d98d4350ea9c3d9494a AS npmcache
RUN set -eux; \
    npm cache add --cache /opt/npm-cache pako@1.0.11 hdr-histogram-js@3.0.1 base64-js@1.5.1 @assemblyscript/loader@0.19.23; \
    chmod -R a+rX /opt/npm-cache

FROM node:22-bookworm@sha256:0557ac14e0d45d02ed563067b82856ca5e7aa3437fa28d98d4350ea9c3d9494a
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 NPM_CONFIG_UPDATE_NOTIFIER=false \
    npm_config_cache=/opt/npm-cache npm_config_offline=true npm_config_audit=false npm_config_fund=false TZ=UTC
# Debian packages come from snapshot.debian.org at one fixed time, so the pinned versions (and the dependencies
# they pull in) stay installable and every build installs the same packages.
RUN set -eux; \
    ts=20261019T000000Z; \
    printf 'Types: deb\nURIs: http://snapshot.debian.org/archive/%s/%s\nSuites: %s\nComponents: main\nSigned-By: /usr/share/keyrings/debian-archive-keyring.gpg\n\n' \
        debian "$ts" 'bookworm bookworm-updates' debian-security "$ts" bookworm-security > /etc/apt/sources.list.d/debian.sources; \
    apt-get -o Acquire::Check-Valid-Until=false -o Acquire::Retries=5 update; \
    apt-get install -y --no-install-recommends -o Acquire::Retries=5 python3=3.11.2-1+b1 git=1:2.39.5-0+deb12u3 curl=7.88.1-10+deb12u15 ca-certificates=20250419~deb12u1 bash=5.2.15-2+b13 procps=2:4.0.2-3 tmux=3.3a-3; \
    rm -rf /var/lib/apt/lists/*
COPY --from=npmcache /opt/npm-cache/ /opt/npm-cache/
COPY --from=hdrhistogram /opt/hdrhistogram-2.1.12/ /opt/hdrhistogram-2.1.12/
RUN chmod -R a+rX,a-w /opt/hdrhistogram-2.1.12 && chmod -R a+rwX /opt/npm-cache
COPY --from=source --chown=1000:1000 /src/ /workspace/
RUN git config --system --add safe.directory /workspace
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
