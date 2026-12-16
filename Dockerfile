FROM node:22-alpine AS frontend
WORKDIR /web
COPY frontend/package.json ./
RUN npm install
COPY frontend/ ./
RUN npm run build

FROM golang:1.27-bookworm AS backend
RUN apt-get update && apt-get install -y --no-install-recommends libvips-dev pkg-config && rm -rf /var/lib/apt/lists/*
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
COPY --from=frontend /web/dist/ ./internal/app/web/static/
RUN go mod tidy && CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o /out/relay ./cmd/relay

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends libvips42 ca-certificates && rm -rf /var/lib/apt/lists/* && useradd --system --uid 10001 --home /nonexistent relay
WORKDIR /app
COPY --from=backend /out/relay /usr/local/bin/relay
ENV RELAY_LISTEN=:8080 RELAY_DATA_DIR=/data RELAY_CACHE_DIR=/cache GIN_MODE=release
RUN mkdir -p /data /cache && chown relay:relay /data /cache
USER relay
EXPOSE 8080
VOLUME ["/data", "/cache"]
ENTRYPOINT ["relay"]
