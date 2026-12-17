# Relay Engine

A lightweight content resource mapping and processing engine designed to run behind an existing reverse proxy such as Nginx.

Relay Engine is not a general-purpose reverse proxy, web server, or object storage service. Nginx remains responsible for TLS, domains, ordinary file delivery, and general traffic routing. Relay Engine only handles content paths explicitly routed to it.

## MVP features

- File Map management UI and REST API
- HTTP backend and local-directory content sources
- Per-map authentication: none, local HMAC JWT, or remote validation
- Credential extraction from Authorization Bearer, a configurable HTTP header, or a configurable cookie
- Image transformation through system libvips (via bimg)
- SQLite-backed configuration with atomic in-memory runtime snapshots
- Runtime-configurable bounded disk cache for transformed image responses (TTL and capacity managed in the UI)
- Per-File Map source image format allowlists and named transformation presets (avatar, thumbnail, card)
- Docker deployment

## Architecture

```text
Client -> Nginx -> Relay Engine -> existing HTTP backend / local mounted directory
                              -> libvips image processing
                              -> optional authentication service
```

## Quick start

Generate an admin token and start the service:

```bash
export RELAY_ADMIN_TOKEN="$(openssl rand -hex 32)"
docker compose pull
docker compose up -d
```

Open http://127.0.0.1:8080 and enter the admin token.

The SQLite database and derived image cache use persistent Docker volumes (`relay-data` and `relay-cache`). Mount local content directories read-only into the container before creating local File Maps.

Authentication credentials can be read from `Authorization: Bearer`, a configured header such as `X-Access-Token`, or a configured cookie such as `access_token`. Private image cache keys are scoped to the selected credential source.

## Content URLs

A File Map such as `/images/` maps to an HTTP backend or a local directory. Its default output format and quality are configured in the management UI. The original source file is never modified. Ordinary image requests need no query parameters.

Optional transformations use one opaque encrypted token:
- `?t=<opaque-base64url-token>`

The encrypted payload is JSON with optional fields `w` (width), `h` (height), `q` (quality), `f` (format), `fit`, `p` (crop position), `r` (rotation), `fl` (flip), `fo` (flop), `cx/cy/cw/ch` (manual crop rectangle), `tr` (trim), and required `e` (Unix expiry). Tokens use AES-256-GCM with a key derived from the File Map's image signing secret and the File Map ID as authenticated associated data. They are opaque, bound to one File Map, expire within 30 days, and cannot be modified without detection. Keep the encryption secret on your application server; never ship it to browsers. Generate one with `openssl rand -hex 32` and use the same secret in the File Map and your application backend. Raw `w`, `h`, `q`, `format`, `fit`, and `position` query parameters are rejected.

Example Go token creation (run only in your application backend):

```go
payload := struct {
    Width int `json:"w,omitempty"`
    Height int `json:"h,omitempty"`
    Quality int `json:"q,omitempty"`
    Format string `json:"f,omitempty"`
    Fit string `json:"fit,omitempty"`
    Position string `json:"p,omitempty"`
    Expires int64 `json:"e"`
}{400, 400, 82, "webp", "cover", "smart", time.Now().Add(5*time.Minute).Unix()}
raw, _ := json.Marshal(payload)
key := sha256.Sum256([]byte(imageSigningSecret))
block, _ := aes.NewCipher(key[:])
aead, _ := cipher.NewGCM(block)
nonce := make([]byte, aead.NonceSize())
_, _ = rand.Read(nonce)
sealed := aead.Seal(nonce, nonce, raw, []byte(strconv.FormatUint(uint64(fileMapID), 10)))
token := base64.RawURLEncoding.EncodeToString(sealed)
imageURL := baseURL + "/images/avatar.jpg?t=" + token
```

The expiry must be a Unix timestamp in the future and no more than 30 days away.

Allowed values: `f=original|auto|webp|avif|jpeg|png`; `fit=inside|contain|cover|fill|outside`; `p=center|top|right|bottom|left|smart`; `r=0|90|180|270`. Manual crop coordinates are measured in source pixels after orientation has been applied; `cw` and `ch` must be positive and the crop rectangle must fit within the source image. `tr=true` trims the image to its non-background bounds. Requested resize dimensions are limited to 4096 pixels per side and 16 megapixels total. Source and processed images are limited to 8192 pixels per side, 40 megapixels, and 32 MiB. EXIF/GPS metadata stripping is enabled by default for transformed outputs and can be configured per File Map.

## Go SDK

Use `github.com/mgl-pub/relay-engine/sdk/imageurl` from a trusted Go backend to generate encrypted transformation URLs, including named presets. The SDK uses the same AES-256-GCM payload format and File Map binding as the server. See [sdk/imageurl/README.md](sdk/imageurl/README.md) for installation and examples. Never expose the signing secret to browsers or mobile clients.

## Future media processing

Video, audio, PDF, and Office processing are not part of the current request path. The recommended architecture is an isolated asynchronous worker pool rather than loading FFmpeg or LibreOffice into the main HTTP process. See [docs/media-processing-assessment.md](docs/media-processing-assessment.md) for the capability and security assessment.

## Configuration

- `RELAY_LISTEN`: listen address (default `:8080`)
- `RELAY_DATA_DIR`: persistent data directory (default `./data`)
- `RELAY_CACHE_DIR`: derived image cache directory (default `./data/cache`); cache data is safe to delete
- `RELAY_ADMIN_TOKEN`: required bearer token for the management API

The management UI's **服务设置** page controls the service-wide image cache TTL (1 minute–30 days) and capacity (16 MiB–1 TiB). Changes are persisted in SQLite, applied immediately, and pruned against the new policy. Each File Map's image settings also include a source-format allowlist and editable named presets. The default allowed source formats are JPEG, PNG, WebP, and AVIF.

## Important MVP limitations

- JWT currently supports HMAC algorithms only (HS256/384/512); asymmetric/JWKS support is planned.
- Remote authentication expects JSON `{ "authenticated": true, "subject": "..." }` and fails closed.
- Remote auth and backend URLs are administrator-configured; deploy behind a trusted network boundary and do not expose the management API publicly.
- Configure Nginx to route only content paths requiring Relay Engine processing to this service.
- The first release focuses on image transformation; video, audio, document processing, distributed cache, and fine-grained authorization are not implemented yet.

## Development

```bash
go mod tidy
go test ./...
cd frontend && npm install && npm run build
```

The backend requires system libvips development files to compile bimg.
