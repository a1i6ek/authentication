# syntax=docker/dockerfile:1
#
# The Auth API server. Build context: the repository root.
#
#   docker build -t auth-api .
#
# A static binary on Alpine, run as an unprivileged user with nothing else in
# the image it could use: no compiler, no sources, no shell tools beyond
# BusyBox's (whose wget the healthcheck uses).

FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY cmd ./cmd
# Everything else of the server, the schema (embedded beside its package)
# included, is under internal/. The shipped translations are a Go package of
# their own at the top (i18n/i18n.go embeds the JSON beside it), because the
# sign-in app reads the same files.
COPY internal ./internal
COPY i18n ./i18n
ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/auth ./cmd/auth

FROM alpine:3.22
ARG VERSION=dev
LABEL org.opencontainers.image.title="auth-api" \
	org.opencontainers.image.version="${VERSION}" \
	org.opencontainers.image.source="https://github.com/a1i6ek/authentication"
RUN apk add --no-cache ca-certificates tzdata && adduser -D -H -u 10001 auth
WORKDIR /app
COPY --from=build /out/auth ./auth
USER 10001:10001
ENV GIN_MODE=release AUTH_ADDR=:8080
# Every API, the admin API included: never published; only the apps reach it.
# 9464 is /metrics, when AUTH_METRICS_ADDR asks for it: only a scraper.
EXPOSE 8080 9464
ENTRYPOINT ["/app/auth"]
