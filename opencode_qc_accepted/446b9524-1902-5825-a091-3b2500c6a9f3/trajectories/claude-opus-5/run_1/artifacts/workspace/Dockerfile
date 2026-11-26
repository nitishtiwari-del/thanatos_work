FROM node:22-alpine

RUN mkdir -p /linkfinder/output && \
    adduser --disabled-password --shell /sbin/nologin linkfinder

WORKDIR /linkfinder/

COPY package.json package-lock.json /linkfinder/
RUN npm ci --omit=dev

COPY . /linkfinder/

RUN chown -R linkfinder:linkfinder /linkfinder

USER linkfinder

ENTRYPOINT ["node", "/linkfinder/linkfinder.js"]
