FROM thanatos-verify-rust:latest AS toolchain

FROM docker.io/eclipse-temurin:17-jdk-jammy@sha256:51d32af96fb8a13ffbc96c719d7b05447a04ca69f314627d64050a64ecd13057

ENV DEBIAN_FRONTEND=noninteractive

COPY --from=toolchain /usr/local/cargo /usr/local/cargo
COPY --from=toolchain /usr/local/rustup /usr/local/rustup
RUN apt-get update && apt-get install -y --no-install-recommends build-essential && rm -rf /var/lib/apt/lists/*
ENV CARGO_HOME=/usr/local/cargo RUSTUP_HOME=/usr/local/rustup
ENV CARGO_NET_OFFLINE=true
ENV PATH=/usr/local/cargo/bin:$PATH

WORKDIR /workspace

CMD ["/bin/sh"]
