FROM thanatos-verify-rust:latest AS toolchain

FROM docker.io/library/python:3.11-bookworm@sha256:b99029c95d3d37fb1e4e76d287f7984373dca77c665885986e31b2c95260c13c

ENV DEBIAN_FRONTEND=noninteractive

COPY --from=toolchain /usr/local/cargo /usr/local/cargo
COPY --from=toolchain /usr/local/rustup /usr/local/rustup
RUN apt-get update && apt-get install -y --no-install-recommends build-essential && rm -rf /var/lib/apt/lists/*
ENV CARGO_HOME=/usr/local/cargo RUSTUP_HOME=/usr/local/rustup
ENV CARGO_NET_OFFLINE=true
ENV PATH=/usr/local/cargo/bin:$PATH

WORKDIR /workspace

CMD ["/bin/sh"]
