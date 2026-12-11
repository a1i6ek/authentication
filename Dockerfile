# syntax=docker/dockerfile:1
# id-server: the API, a static binary. Context: the repository root.
#   docker build -t id-server .

FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY i18n ./i18n
ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/id ./cmd/id

FROM alpine:3.22
ARG VERSION=dev
LABEL org.opencontainers.image.title="id-server" \
	org.opencontainers.image.version="${VERSION}" \
	org.opencontainers.image.source="https://github.com/a1i6ek/id"
RUN apk add --no-cache ca-certificates tzdata && adduser -D -H -u 10001 id
WORKDIR /app
COPY --from=build /out/id ./id
USER 10001:10001
ENV GIN_MODE=release ID_ADDR=:8080
# 8080 carries the admin API: never published, only the apps reach it.
EXPOSE 8080 9464
ENTRYPOINT ["/app/id"]
