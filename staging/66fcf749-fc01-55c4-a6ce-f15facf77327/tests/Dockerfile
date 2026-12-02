FROM thanatos-verify-go:latest AS toolchain

FROM docker.io/library/node:20-bookworm@sha256:8f693eaa7e0a8e71560c9a82b55fd54c2ae920a2ba5d2cde28bac7d1c01c9ba5

ENV DEBIAN_FRONTEND=noninteractive

COPY --from=toolchain /usr/local/go /usr/local/go
ENV GOPATH=/go
ENV GOFLAGS=-mod=mod
ENV GOTOOLCHAIN=local
ENV PATH=/usr/local/go/bin:$PATH

WORKDIR /workspace

CMD ["/bin/sh"]
