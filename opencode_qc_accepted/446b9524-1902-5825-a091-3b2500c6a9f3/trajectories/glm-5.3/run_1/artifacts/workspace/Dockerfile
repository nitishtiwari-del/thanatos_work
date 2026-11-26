FROM node:22-alpine

RUN mkdir -p /linkfinder/output && \
    addgroup -S linkfinder && \
    adduser -S -G linkfinder -h /linkfinder linkfinder

COPY . /linkfinder/

WORKDIR /linkfinder/

RUN chown -R linkfinder:linkfinder /linkfinder && \
    npm install --omit=dev

USER linkfinder

ENTRYPOINT ["node", "/linkfinder/linkfinder.js"]
