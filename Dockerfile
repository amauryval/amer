# syntax=docker/dockerfile:1
# The platform's library (github.com/MyAppLibs/go-pkg) is a private repository: the
# build reads it with a token given as the BuildKit secret `github_token`
# (docker build --secret id=github_token,env=PLATFORM_TOKEN .), passed to git for one command through
# GIT_CONFIG_* and never written to a layer.

# ─────────────────────────────────────────────
# Stage 1 — Build Go server binary, pure Go (the SQLite driver needs no cgo)
# ─────────────────────────────────────────────
FROM golang:1.27.5-bookworm AS go-builder
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_DATE=unknown
ENV GOPRIVATE=github.com/MyAppLibs/*,github.com/amauryval/*
WORKDIR /build
COPY . .
RUN --mount=type=secret,id=github_token,env=GITHUB_TOKEN \
    GIT_CONFIG_COUNT=1 \
    GIT_CONFIG_KEY_0="url.https://x-access-token:${GITHUB_TOKEN}@github.com/.insteadOf" \
    GIT_CONFIG_VALUE_0="https://github.com/" \
    go mod download
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w \
        -X github.com/MyAppLibs/go-pkg/version.Version=${VERSION} \
        -X github.com/MyAppLibs/go-pkg/version.Commit=${COMMIT} \
        -X github.com/MyAppLibs/go-pkg/version.BuildDate=${BUILD_DATE}" \
    -trimpath -o amer ./cmd/amer

# ─────────────────────────────────────────────
# Stage 2 — Final minimal image
# ─────────────────────────────────────────────
FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --uid 10001 --no-create-home amer \
    && mkdir -p /data \
    && chown amer:amer /data
COPY --from=go-builder /build/amer /amer

VOLUME /data
EXPOSE 3000

ENV HOST=0.0.0.0
ENV PORT=3000
ENV TRUSTED_PROXIES=1

ENTRYPOINT ["sh", "-c", "chown -R amer:amer /data && exec setpriv --reuid=10001 --regid=10001 --init-groups /amer"]
