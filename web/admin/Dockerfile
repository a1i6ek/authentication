# syntax=docker/dockerfile:1
# admin-app: the admin panel. Context: the repository root, like the others.
#   docker build -f web/admin/Dockerfile --build-arg ORIGIN=https://admin.example.com -t admin-app .

FROM oven/bun:1.4.2-alpine AS build
# The app's own address, built in: adapter-node does not read it at run time.
ARG ORIGIN
WORKDIR /src/web/admin
COPY web/admin/package.json web/admin/bun.lock web/admin/bunfig.toml ./
RUN --mount=type=cache,target=/root/.bun/install/cache bun install --frozen-lockfile --ignore-scripts
COPY web/admin /src/web/admin
RUN ORIGIN="${ORIGIN}" bun run build \
	&& rm -rf node_modules \
	&& bun install --frozen-lockfile --production --ignore-scripts

FROM node:24-alpine
ARG VERSION=dev
LABEL org.opencontainers.image.title="admin-app" \
	org.opencontainers.image.version="${VERSION}" \
	org.opencontainers.image.source="https://github.com/a1i6ek/id"
WORKDIR /app
ENV NODE_ENV=production PORT=3001
# Owned by root, run as node: the server cannot change its own code.
COPY --from=build --chown=root:root /src/web/admin/package.json ./
COPY --from=build --chown=root:root /src/web/admin/node_modules ./node_modules
COPY --from=build --chown=root:root /src/web/admin/build ./build
USER node
EXPOSE 3001
CMD ["node", "build"]
