// Package imageurl creates opaque image transformation URLs for Relay Engine.
//
// Keep the signing secret on a trusted application server. Never expose it to
// browsers or mobile clients.
package imageurl

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const maxTokenTTL = 30 * 24 * time.Hour

// Params describes a transformation supported by the Relay Engine image endpoint.
// Zero values inherit the File Map defaults.
type Params struct {
	Width    int    `json:"w,omitempty"`
	Height   int    `json:"h,omitempty"`
	Quality  int    `json:"q,omitempty"`
	Format   string `json:"f,omitempty"`
	Fit      string `json:"fit,omitempty"`
	Position string `json:"p,omitempty"`
	Preset string `json:"preset,omitempty"`
	Rotate int `json:"r,omitempty"`
	Flip bool `json:"fl,omitempty"`
	Flop bool `json:"fo,omitempty"`
	CropX int `json:"cx,omitempty"`
	CropY int `json:"cy,omitempty"`
	CropW int `json:"cw,omitempty"`
	CropH int `json:"ch,omitempty"`
	Trim bool `json:"tr,omitempty"`
	Expires int64 `json:"e"`
}

type payload Params

// Signer binds tokens to one File Map. The secret must be the same value
// configured in that File Map's image signing secret.
type Signer struct {
	FileMapID uint64
	Secret    []byte
}

// Sign encrypts Params and returns a base64url token accepted as the sole
// query parameter (?t=...) by Relay Engine.
func (s Signer) Sign(params Params) (string, error) {
	now := time.Now()
	if params.Expires == 0 {
		return "", errors.New("imageurl: expiry is required")
	}
	expiry := time.Unix(params.Expires, 0)
	if !expiry.After(now) || expiry.After(now.Add(maxTokenTTL)) {
		return "", errors.New("imageurl: expiry must be in the next 30 days")
	}
	if err := validate(params); err != nil {
		return "", err
	}
	if len(s.Secret) < 32 {
		return "", errors.New("imageurl: secret must contain at least 32 bytes")
	}

	raw, err := json.Marshal(payload(params))
	if err != nil {
		return "", fmt.Errorf("imageurl: encode payload: %w", err)
	}
	key := sha256.Sum256(s.Secret)
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", fmt.Errorf("imageurl: initialize cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("imageurl: initialize AEAD: %w", err)
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("imageurl: generate nonce: %w", err)
	}
	aad := []byte(strconv.FormatUint(s.FileMapID, 10))
	sealed := aead.Seal(nonce, nonce, raw, aad)
	return base64.RawURLEncoding.EncodeToString(sealed), nil
}

// URL builds an image URL with exactly one encrypted transformation parameter.
// Existing query parameters are rejected to avoid producing URLs Relay Engine
// will refuse.
func (s Signer) URL(baseURL string, params Params) (string, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u.Scheme == "" || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", errors.New("imageurl: base URL must be absolute HTTP(S)")
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("imageurl: base URL must not contain query or fragment")
	}
	token, err := s.Sign(params)
	if err != nil {
		return "", err
	}
	u.RawQuery = "t=" + url.QueryEscape(token)
	return u.String(), nil
}

func validate(p Params) error {
	if len(p.Preset) > 40 {
		return errors.New("imageurl: preset name exceeds 40 characters")
	}
	if p.Width < 0 || p.Height < 0 || p.Width > 4096 || p.Height > 4096 ||
		int64(p.Width)*int64(p.Height) > 16_000_000 {
		return errors.New("imageurl: dimensions exceed the 4096px / 16MP limit")
	}
	if p.Quality < 0 || p.Quality > 100 {
		return errors.New("imageurl: quality must be between 1 and 100 when specified")
	}
	switch p.Format {
	case "", "original", "auto", "webp", "avif", "jpeg", "png":
	default:
		return errors.New("imageurl: unsupported output format")
	}
	switch p.Fit {
	case "", "inside", "contain", "cover", "fill", "outside":
	default:
		return errors.New("imageurl: unsupported fit mode")
	}
	switch p.Position {
	case "", "center", "top", "right", "bottom", "left", "smart":
	default:
		return errors.New("imageurl: unsupported crop position")
	}
	switch p.Rotate {
	case 0, 90, 180, 270:
	default:
		return errors.New("imageurl: rotation must be 0, 90, 180, or 270")
	}
	if p.CropX < 0 || p.CropY < 0 || p.CropW < 0 || p.CropH < 0 ||
		p.CropX > 8192 || p.CropY > 8192 || p.CropW > 8192 || p.CropH > 8192 {
		return errors.New("imageurl: crop rectangle is out of range")
	}
	cropRequested := p.CropX != 0 || p.CropY != 0 || p.CropW != 0 || p.CropH != 0
	if cropRequested && (p.CropW == 0 || p.CropH == 0) {
		return errors.New("imageurl: crop requires positive cw and ch")
	}
	if cropRequested && (p.CropX+p.CropW > 8192 || p.CropY+p.CropH > 8192) {
		return errors.New("imageurl: crop rectangle exceeds the supported bounds")
	}
	fit := p.Fit
	if fit == "" {
		fit = "inside"
	}
	if p.Preset == "" && (fit == "cover" || fit == "fill") && (p.Width == 0 || p.Height == 0) {
		return errors.New("imageurl: cover and fill require both width and height")
	}
	if p.Preset == "" && p.Position != "" && fit != "cover" {
		return errors.New("imageurl: crop position requires cover fit")
	}
	if strings.TrimSpace(p.Format) != p.Format {
		return errors.New("imageurl: format must not contain surrounding whitespace")
	}
	return nil
}
