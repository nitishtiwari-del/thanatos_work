FROM thanatos-verify-go:latest AS toolchain

FROM docker.io/library/python:3.11-bookworm@sha256:b99029c95d3d37fb1e4e76d287f7984373dca77c665885986e31b2c95260c13c

ENV DEBIAN_FRONTEND=noninteractive

COPY --from=toolchain /usr/local/go /usr/local/go
ENV GOPATH=/go
ENV GOFLAGS=-mod=mod
ENV GOTOOLCHAIN=local
ENV PATH=/usr/local/go/bin:$PATH

ENV FORGE_BUILD_TRACE=/logs/verifier/build.trace
RUN mkdir -p /logs/verifier

# The build trace exists only because the target build tool is wrapped here. An
# agent that controls this environment can suppress it, so C7-BUILD-ORDER is a
# recorded agent-side signal rather than a tamper-proof one.
RUN mv /usr/local/go/bin/go /usr/local/go/bin/go.real \
    && printf '%s\n' \
        '#!/bin/sh' \
        'printf "%s\t%s\n" "$0" "$*" >> "${FORGE_BUILD_TRACE:-/dev/null}"' \
        'exec /usr/local/go/bin/go.real "$@"' \
        > /usr/local/go/bin/go \
    && chmod 755 /usr/local/go/bin/go

WORKDIR /workspace

COPY workspace/ /workspace/

CMD ["/bin/sh"]
