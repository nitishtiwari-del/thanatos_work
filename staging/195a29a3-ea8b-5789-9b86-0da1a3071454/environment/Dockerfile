FROM thanatos-verify-rust:latest AS toolchain

FROM docker.io/library/node:20-bookworm@sha256:8f693eaa7e0a8e71560c9a82b55fd54c2ae920a2ba5d2cde28bac7d1c01c9ba5

ENV DEBIAN_FRONTEND=noninteractive

COPY --from=toolchain /usr/local/cargo /usr/local/cargo
COPY --from=toolchain /usr/local/rustup /usr/local/rustup
RUN apt-get update && apt-get install -y --no-install-recommends build-essential && rm -rf /var/lib/apt/lists/*
ENV CARGO_HOME=/usr/local/cargo RUSTUP_HOME=/usr/local/rustup
ENV CARGO_NET_OFFLINE=true
ENV PATH=/usr/local/cargo/bin:$PATH

ENV FORGE_BUILD_TRACE=/logs/verifier/build.trace
RUN mkdir -p /logs/verifier

# The build trace exists only because the target build tool is wrapped here. An
# agent that controls this environment can suppress it, so C7-BUILD-ORDER is a
# recorded agent-side signal rather than a tamper-proof one.
RUN mv /usr/local/cargo/bin/cargo /usr/local/cargo/bin/cargo.real \
    && printf '%s\n' \
        '#!/bin/sh' \
        'printf "%s\t%s\n" "$0" "$*" >> "${FORGE_BUILD_TRACE:-/dev/null}"' \
        'exec /usr/local/cargo/bin/cargo.real "$@"' \
        > /usr/local/cargo/bin/cargo \
    && chmod 755 /usr/local/cargo/bin/cargo

WORKDIR /workspace

COPY workspace/ /workspace/

CMD ["/bin/sh"]
