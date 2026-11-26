FROM node:24-bookworm-slim

WORKDIR /app

COPY package.json ./
COPY bin ./bin
COPY src ./src
COPY config ./config
COPY themes ./themes

USER 1001:1001

ENTRYPOINT ["node", "/app/bin/vivid.js"]
