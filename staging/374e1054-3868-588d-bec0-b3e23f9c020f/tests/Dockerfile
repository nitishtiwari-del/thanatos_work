FROM docker.io/library/node:20-bookworm@sha256:8f693eaa7e0a8e71560c9a82b55fd54c2ae920a2ba5d2cde28bac7d1c01c9ba5

ENV DEBIAN_FRONTEND=noninteractive

ENV npm_config_offline=true
ENV PATH=/usr/local/bin:$PATH
RUN ln -sf /usr/local/lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm && ln -sf /usr/local/lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx && if [ -e /usr/local/lib/node_modules/typescript/bin/tsc ]; then ln -sf /usr/local/lib/node_modules/typescript/bin/tsc /usr/local/bin/tsc; fi

WORKDIR /workspace

CMD ["/bin/sh"]
