FROM docker.io/library/rust:1.77-bookworm@sha256:83101f6985c93e1e6501b3375de188ee3d2cbb89968bcc91611591f9f447bd42

ENV DEBIAN_FRONTEND=noninteractive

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
