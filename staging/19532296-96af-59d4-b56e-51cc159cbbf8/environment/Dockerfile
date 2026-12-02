FROM docker.io/library/node:20-bookworm@sha256:8f693eaa7e0a8e71560c9a82b55fd54c2ae920a2ba5d2cde28bac7d1c01c9ba5

ENV DEBIAN_FRONTEND=noninteractive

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
