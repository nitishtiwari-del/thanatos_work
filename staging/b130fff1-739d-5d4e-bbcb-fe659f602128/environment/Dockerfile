FROM thanatos-verify-ts:latest AS toolchain

FROM docker.io/library/rust:1.77-bookworm@sha256:83101f6985c93e1e6501b3375de188ee3d2cbb89968bcc91611591f9f447bd42

ENV DEBIAN_FRONTEND=noninteractive

COPY --from=toolchain /usr/local/bin/node /usr/local/bin/node
COPY --from=toolchain /usr/local/lib/node_modules /usr/local/lib/node_modules
ENV npm_config_offline=true
ENV PATH=/usr/local/bin:$PATH
RUN ln -sf /usr/local/lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm && ln -sf /usr/local/lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx && if [ -e /usr/local/lib/node_modules/typescript/bin/tsc ]; then ln -sf /usr/local/lib/node_modules/typescript/bin/tsc /usr/local/bin/tsc; fi

ENV FORGE_BUILD_TRACE=/logs/verifier/build.trace
RUN mkdir -p /logs/verifier

# The build trace exists only because the target build tool is wrapped here. An
# agent that controls this environment can suppress it, so C7-BUILD-ORDER is a
# recorded agent-side signal rather than a tamper-proof one.
RUN mv /usr/local/bin/npm /usr/local/bin/npm.real \
    && printf '%s\n' \
        '#!/bin/sh' \
        'printf "%s\t%s\n" "$0" "$*" >> "${FORGE_BUILD_TRACE:-/dev/null}"' \
        'exec /usr/local/bin/npm.real "$@"' \
        > /usr/local/bin/npm \
    && chmod 755 /usr/local/bin/npm

WORKDIR /workspace

COPY workspace/ /workspace/

CMD ["/bin/sh"]
