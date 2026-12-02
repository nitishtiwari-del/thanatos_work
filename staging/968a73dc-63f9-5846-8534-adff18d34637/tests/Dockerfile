FROM thanatos-verify-ts:latest AS toolchain

FROM docker.io/library/golang:1.22-bookworm@sha256:3d699e4d15d0f8f13c9195c0632a16702b8cbdece2955af1c23b37ae5d55a253

ENV DEBIAN_FRONTEND=noninteractive

COPY --from=toolchain /usr/local/bin/node /usr/local/bin/node
COPY --from=toolchain /usr/local/lib/node_modules /usr/local/lib/node_modules
ENV npm_config_offline=true
ENV PATH=/usr/local/bin:$PATH
RUN ln -sf /usr/local/lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm && ln -sf /usr/local/lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx && if [ -e /usr/local/lib/node_modules/typescript/bin/tsc ]; then ln -sf /usr/local/lib/node_modules/typescript/bin/tsc /usr/local/bin/tsc; fi

WORKDIR /workspace

CMD ["/bin/sh"]
