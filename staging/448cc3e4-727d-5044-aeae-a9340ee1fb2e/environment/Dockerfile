FROM thanatos-verify-go:latest AS toolchain

FROM docker.io/eclipse-temurin:17-jdk-jammy@sha256:51d32af96fb8a13ffbc96c719d7b05447a04ca69f314627d64050a64ecd13057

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
