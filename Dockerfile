FROM --platform=$BUILDPLATFORM node:24-alpine3.23 AS frontend
WORKDIR /web
COPY frontend/package.json ./
RUN npm install --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

FROM --platform=$TARGETPLATFORM golang:1.27-alpine3.23 AS backend
RUN apk add --no-cache build-base pkgconf vips-dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /web/dist/ ./internal/app/web/static/
RUN CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o /out/relay ./cmd/relay

FROM --platform=$TARGETPLATFORM alpine:3.23
RUN apk add --no-cache ca-certificates vips vips-heif \
    && addgroup -S -g 10001 relay \
    && adduser -S -D -H -u 10001 -G relay relay
WORKDIR /app
COPY --from=backend /out/relay /usr/local/bin/relay
ENV RELAY_LISTEN=:8080 RELAY_DATA_DIR=/data RELAY_CACHE_DIR=/cache GIN_MODE=release VIPS_CONCURRENCY=2
RUN mkdir -p /data /cache && chown relay:relay /data /cache
USER 10001:10001
EXPOSE 8080
VOLUME ["/data", "/cache"]
ENTRYPOINT ["relay"]
