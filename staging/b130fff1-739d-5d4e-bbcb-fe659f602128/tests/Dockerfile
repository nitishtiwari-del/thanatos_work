FROM thanatos-verify-ts:latest AS toolchain

FROM docker.io/library/rust:1.77-bookworm@sha256:83101f6985c93e1e6501b3375de188ee3d2cbb89968bcc91611591f9f447bd42

ENV DEBIAN_FRONTEND=noninteractive

COPY --from=toolchain /usr/local/bin/node /usr/local/bin/node
COPY --from=toolchain /usr/local/lib/node_modules /usr/local/lib/node_modules
ENV npm_config_offline=true
ENV PATH=/usr/local/bin:$PATH
RUN ln -sf /usr/local/lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm && ln -sf /usr/local/lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx && if [ -e /usr/local/lib/node_modules/typescript/bin/tsc ]; then ln -sf /usr/local/lib/node_modules/typescript/bin/tsc /usr/local/bin/tsc; fi

WORKDIR /workspace

CMD ["/bin/sh"]
