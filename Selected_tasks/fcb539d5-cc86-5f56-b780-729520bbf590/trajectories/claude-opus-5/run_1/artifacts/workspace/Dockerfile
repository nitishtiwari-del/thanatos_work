FROM node:22-slim

WORKDIR /jHiccup
COPY package.json package-lock.json ./
RUN npm ci --omit=dev
COPY . .
