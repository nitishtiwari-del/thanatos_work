FROM thanatos-verify-py:latest AS toolchain

FROM docker.io/library/golang:1.22-bookworm@sha256:3d699e4d15d0f8f13c9195c0632a16702b8cbdece2955af1c23b37ae5d55a253

ENV DEBIAN_FRONTEND=noninteractive

COPY --from=toolchain /usr/local/bin /usr/local/bin
COPY --from=toolchain /usr/local/lib /usr/local/lib

WORKDIR /workspace

CMD ["/bin/sh"]
