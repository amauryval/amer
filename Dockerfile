# syntax=docker/dockerfile:1

# ─────────────────────────────────────────────
# Stage 1 — Build the admin
# ─────────────────────────────────────────────
FROM node:26.3.1-bookworm-slim AS front-builder
WORKDIR /build
COPY web/package.json web/package-lock.json web/.npmrc ./
RUN npm ci
COPY web/ ./
RUN npm run build-only

# ─────────────────────────────────────────────
# Stage 2 — Build the binary, pure Go (the SQLite driver needs no cgo)
# ─────────────────────────────────────────────
FROM golang:1.27.5-bookworm AS go-builder
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_DATE=unknown
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=front-builder /build/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w \
        -X github.com/amauryval/amer/internal/version.Version=${VERSION} \
        -X github.com/amauryval/amer/internal/version.Commit=${COMMIT} \
        -X github.com/amauryval/amer/internal/version.BuildDate=${BUILD_DATE}" \
    -trimpath -o amer ./cmd/amer

# ─────────────────────────────────────────────
# Stage 3 — Final minimal image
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
ENV WORK_DIR=/data
ENV MIGRATIONS_DIR=/data/migrations

ENTRYPOINT ["sh", "-c", "chown -R amer:amer /data && exec setpriv --reuid=10001 --regid=10001 --init-groups /amer \"$@\"", "amer"]
CMD ["serve"]
