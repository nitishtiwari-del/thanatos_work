FROM node:22-alpine

RUN mkdir -p /linkfinder/output

WORKDIR /linkfinder/

COPY package.json package-lock.json ./

RUN npm ci --omit=dev

COPY . /linkfinder/

RUN chown -R node:node /linkfinder

USER node

ENTRYPOINT ["node", "/linkfinder/linkfinder.js"]
