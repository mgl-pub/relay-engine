# Relay Engine Go Image URL SDK

The SDK is a small standard-library-only package for creating the encrypted image URL tokens accepted by Relay Engine. It must run in a trusted backend; the signing secret must never be embedded in browser or mobile application code.

## Install

```bash
go get github.com/mgl-pub/relay-engine/sdk/imageurl
```

## Configure

Use the same 32+ byte secret configured on the target File Map. Keep the File Map ID and secret in server-side configuration.

```go
package images

import (
	"time"

	"github.com/mgl-pub/relay-engine/sdk/imageurl"
)

func AvatarURL(relayBase string, fileMapID uint64, signingSecret []byte, sourcePath string) (string, error) {
	signer := imageurl.Signer{
		FileMapID: fileMapID,
		Secret:    signingSecret,
	}
	return signer.URL(relayBase+sourcePath, imageurl.Params{
		Preset:   "avatar",
		Width:    256,
		Height:   256,
		Quality:  82,
		Format:   "webp",
		Fit:      "cover",
		Position: "smart",
		Expires:  time.Now().Add(5 * time.Minute).Unix(),
	})
}
```

## Advanced transformations

`Params` also supports `Rotate` (0/90/180/270), `Flip`, `Flop`, `CropX`, `CropY`, `CropW`, `CropH`, and `Trim`. Manual crop coordinates are measured against the source image after orientation has been applied. `CropW` and `CropH` must both be positive; zero-origin crop rectangles are valid.

The SDK validates parameters and expiry locally, then encrypts the payload using AES-256-GCM with the File Map ID as authenticated associated data. Each token uses a fresh random nonce. Relay Engine accepts only the resulting `t` query parameter and enforces the same payload limits.

## Security notes

- Never send the signing secret to an untrusted client.
- Prefer short expirations (minutes) for user-specific or private images.
- The token is bound to one File Map ID and cannot be replayed against another mapping.
- The SDK does not fetch or proxy images; it only constructs signed URLs.
