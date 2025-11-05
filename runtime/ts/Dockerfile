FROM node:jod-alpine3.21 AS dependencies

RUN mkdir /app
RUN npm install -g pnpm
COPY package.json /app/package.json
COPY pnpm-lock.yaml /app/pnpm-lock.yaml
WORKDIR /app
RUN pnpm install --prod

FROM node:jod-alpine3.21 AS build

RUN mkdir /app
RUN npm install -g pnpm
COPY . /app
WORKDIR /app
ENV CI=true
RUN pnpm install --frozen-lockfile
RUN pnpm run build

FROM node:jod-alpine3.21 AS function-base

RUN mkdir /app
COPY --from=dependencies /app/node_modules /app/node_modules
COPY --from=build /app/dist/main.js /app/main.js
COPY package.json /app/package.json
WORKDIR /app
CMD ["node", "main.js"]
