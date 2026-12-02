FROM thanatos-verify-py:latest AS toolchain

FROM docker.io/library/golang:1.22-bookworm@sha256:3d699e4d15d0f8f13c9195c0632a16702b8cbdece2955af1c23b37ae5d55a253

ENV DEBIAN_FRONTEND=noninteractive

COPY --from=toolchain /usr/local/bin /usr/local/bin
COPY --from=toolchain /usr/local/lib /usr/local/lib

ENV FORGE_BUILD_TRACE=/logs/verifier/build.trace
RUN mkdir -p /logs/verifier

# The build trace exists only because the target build tool is wrapped here. An
# agent that controls this environment can suppress it, so C7-BUILD-ORDER is a
# recorded agent-side signal rather than a tamper-proof one.
RUN mv /usr/local/bin/python3 /usr/local/bin/python3.real \
    && printf '%s\n' \
        '#!/bin/sh' \
        'printf "%s\t%s\n" "$0" "$*" >> "${FORGE_BUILD_TRACE:-/dev/null}"' \
        'exec /usr/local/bin/python3.real "$@"' \
        > /usr/local/bin/python3 \
    && chmod 755 /usr/local/bin/python3

WORKDIR /workspace

COPY workspace/ /workspace/

CMD ["/bin/sh"]
