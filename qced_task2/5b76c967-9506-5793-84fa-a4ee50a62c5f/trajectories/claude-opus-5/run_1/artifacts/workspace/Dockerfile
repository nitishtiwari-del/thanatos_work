FROM node:24-alpine

WORKDIR /app
COPY package.json ./
COPY bin bin/
COPY src src/
COPY config config/
COPY themes themes/

USER 1000:1000

ENTRYPOINT ["node", "/app/bin/vivid.js"]
