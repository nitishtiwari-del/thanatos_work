FROM node:22-alpine

COPY bin bin
COPY lib lib
COPY man man
COPY README.rst package.json .

RUN npm install -g .
