# Relay Engine

A lightweight content resource mapping and processing engine designed to run behind an existing reverse proxy such as Nginx.

Relay Engine is not a general-purpose reverse proxy, web server, or object storage service. It maps selected content paths to existing HTTP backends or local directories, applies optional resource authentication, and processes images.

## MVP scope

- File Map management API and runtime configuration snapshots
- HTTP backend and local-directory content sources
- Per-map authentication: none, local JWT, or remote validation
- Image transformation through libvips (via bimg)
- In-memory runtime configuration; SQLite is used only by the management plane
- Lightweight Vue 3 management UI

## Architecture

```text
Client -> Nginx -> Relay Engine -> Existing HTTP backend / local mounted directory
                                  -> libvips image processing
                                  -> optional authentication service
```

Nginx remains responsible for TLS, domains, and ordinary traffic. Relay Engine only handles paths explicitly routed to it.

## Status

MVP development in progress.
