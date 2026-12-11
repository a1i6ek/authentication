# syntax=docker/dockerfile:1
# id-app: the sign-in pages. Context: the repository root, since the app
# imports ../../i18n.
#   docker build -f web/id/Dockerfile --build-arg ORIGIN=https://id.example.com -t id-app .

FROM oven/bun:1.4.2-alpine AS build
# The app's own address, built in: adapter-node does not read it at run time.
ARG ORIGIN
WORKDIR /src/web/id
COPY web/id/package.json web/id/bun.lock web/id/bunfig.toml ./
RUN --mount=type=cache,target=/root/.bun/install/cache bun install --frozen-lockfile --ignore-scripts
COPY i18n /src/i18n
COPY web/id /src/web/id
RUN ORIGIN="${ORIGIN}" bun run build \
	&& rm -rf node_modules \
	&& bun install --frozen-lockfile --production --ignore-scripts

FROM node:24-alpine
ARG VERSION=dev
LABEL org.opencontainers.image.title="id-app" \
	org.opencontainers.image.version="${VERSION}" \
	org.opencontainers.image.source="https://github.com/a1i6ek/id"
WORKDIR /app
ENV NODE_ENV=production PORT=3000
# Owned by root, run as node: the server cannot change its own code.
COPY --from=build --chown=root:root /src/web/id/package.json ./
COPY --from=build --chown=root:root /src/web/id/node_modules ./node_modules
COPY --from=build --chown=root:root /src/web/id/build ./build
USER node
EXPOSE 3000
CMD ["node", "build"]
