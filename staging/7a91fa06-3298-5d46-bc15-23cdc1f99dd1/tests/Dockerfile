FROM thanatos-verify-go:latest AS toolchain

FROM docker.io/library/python:3.11-bookworm@sha256:b99029c95d3d37fb1e4e76d287f7984373dca77c665885986e31b2c95260c13c

ENV DEBIAN_FRONTEND=noninteractive

COPY --from=toolchain /usr/local/go /usr/local/go
ENV GOPATH=/go
ENV GOFLAGS=-mod=mod
ENV GOTOOLCHAIN=local
ENV PATH=/usr/local/go/bin:$PATH

WORKDIR /workspace

CMD ["/bin/sh"]
