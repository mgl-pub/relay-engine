package content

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
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/h2non/bimg"
	"github.com/mgl-pub/relay-engine/internal/filemap"
)

const (
	maxImageTokenBytes = 1024
	maxImageTokenTTL = 30 * 24 * time.Hour
)

type imageTokenPayload struct {
	Width int `json:"w,omitempty"`
	Height int `json:"h,omitempty"`
	Quality int `json:"q,omitempty"`
	Format string `json:"f,omitempty"`
	Fit string `json:"fit,omitempty"`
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

type imageParams struct {
	Width int
	Height int
	Quality int
	Format string
	Fit string
	Position string
	Preset string
	Rotate int
	Flip bool
	Flop bool
	CropX int
	CropY int
	CropW int
	CropH int
	Trim bool
	Requested bool
	Expires int64
}

func imageTokenAEAD(secret string) (cipher.AEAD, error) {
	if len(secret) < 32 { return nil, errors.New("image signing secret must contain at least 32 characters") }
	key := sha256.Sum256([]byte(secret))
	block, err := aes.NewCipher(key[:])
	if err != nil { return nil, err }
	return cipher.NewGCM(block)
}

func parseImageParams(m filemap.Model, r *http.Request) (imageParams, error) {
	params := imageParams{Quality: m.ImageQuality, Format: m.ImageFormat, Fit: "inside"}
	if params.Quality == 0 { params.Quality = 82 }
	if params.Format == "" { params.Format = "original" }
	if r.URL.RawQuery == "" { return params, nil }
	if len(r.URL.RawQuery) > maxImageTokenBytes { return params, errors.New("image token too large") }
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(query) != 1 || len(query["t"]) != 1 || query.Get("t") == "" {
		return params, errors.New("only one encrypted image token is accepted")
	}
	aead, err := imageTokenAEAD(m.ImageSigningSecret)
	if err != nil { return params, err }
	encoded, err := base64.RawURLEncoding.DecodeString(query.Get("t"))
	if err != nil || len(encoded) <= aead.NonceSize()+aead.Overhead() || len(encoded) > maxImageTokenBytes {
		return params, errors.New("malformed image token")
	}
	nonce, ciphertext := encoded[:aead.NonceSize()], encoded[aead.NonceSize():]
	aad := []byte(strconv.FormatUint(uint64(m.ID), 10))
	payloadBytes, err := aead.Open(nil, nonce, ciphertext, aad)
	if err != nil || len(payloadBytes) > 512 { return params, errors.New("invalid image token") }

	var payload imageTokenPayload
	decoder := json.NewDecoder(strings.NewReader(string(payloadBytes)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&payload); err != nil { return params, errors.New("invalid image token payload") }
	if err := decoder.Decode(&struct{}{}); err != io.EOF { return params, errors.New("invalid image token payload") }
	if payload.Expires <= time.Now().Unix() || payload.Expires > time.Now().Add(maxImageTokenTTL).Unix() {
		return params, errors.New("image token expired or expiry too far in the future")
	}
	if payload.Width < 0 || payload.Height < 0 || payload.Width > 4096 || payload.Height > 4096 ||
		int64(payload.Width)*int64(payload.Height) > 16_000_000 || payload.Quality < 0 || payload.Quality > 100 {
		return params, errors.New("image token parameters out of range")
	}
	if payload.Preset != "" {
		found := false
		for _, preset := range m.ImagePresets {
			if preset.Name != payload.Preset { continue }
			params.Width, params.Height = preset.Width, preset.Height
			params.Quality, params.Format = preset.Quality, preset.Format
			params.Fit, params.Position = preset.Fit, preset.Position
			params.Rotate, params.Flip, params.Flop, params.Trim = preset.Rotate, preset.Flip, preset.Flop, preset.Trim
			found = true
			break
		}
		if !found { return params, errors.New("unknown image preset") }
	}
	if payload.Format != "" {
		switch payload.Format { case "original", "auto", "webp", "avif", "jpeg", "png": default: return params, errors.New("unsupported image format") }
		params.Format = payload.Format
	}
	if payload.Fit != "" {
		switch payload.Fit { case "inside", "contain", "cover", "fill", "outside": default: return params, errors.New("unsupported image fit") }
		params.Fit = payload.Fit
	}
	if payload.Position != "" {
		switch payload.Position { case "center", "top", "right", "bottom", "left", "smart": default: return params, errors.New("unsupported crop position") }
		params.Position = payload.Position
	}
	switch payload.Rotate {
	case 0, 90, 180, 270:
	default:
		return params, errors.New("rotation must be 0, 90, 180, or 270")
	}
	if payload.CropX < 0 || payload.CropY < 0 || payload.CropW < 0 || payload.CropH < 0 ||
		payload.CropX > 8192 || payload.CropY > 8192 || payload.CropW > 8192 || payload.CropH > 8192 {
		return params, errors.New("crop rectangle is out of range")
	}
	cropRequested := payload.CropX != 0 || payload.CropY != 0 || payload.CropW != 0 || payload.CropH != 0
	if cropRequested && (payload.CropW == 0 || payload.CropH == 0) {
		return params, errors.New("manual crop requires positive cw and ch")
	}
	if cropRequested && (payload.CropX+payload.CropW > 8192 || payload.CropY+payload.CropH > 8192) {
		return params, errors.New("crop rectangle exceeds the supported image bounds")
	}
	if (params.Fit == "cover" || params.Fit == "fill") && (payload.Width == 0 || payload.Height == 0) {
		return params, errors.New("cover and fill require width and height")
	}
	if params.Position != "" && params.Fit != "cover" { return params, errors.New("crop position requires cover fit") }
	if payload.Width != 0 { params.Width = payload.Width }
	if payload.Height != 0 { params.Height = payload.Height }
	if payload.Quality != 0 { params.Quality = payload.Quality }
	if payload.Rotate != 0 { params.Rotate = payload.Rotate }
	params.Flip = params.Flip || payload.Flip
	params.Flop = params.Flop || payload.Flop
	params.CropX, params.CropY, params.CropW, params.CropH = payload.CropX, payload.CropY, payload.CropW, payload.CropH
	params.Trim = params.Trim || payload.Trim
	params.Preset = payload.Preset
	params.Requested = true
	params.Expires = payload.Expires
	return params, nil
}

func imageMaxAge(options imageParams, now time.Time) int {
	maxAge := 3600
	if options.Expires > 0 {
		remaining := int(time.Unix(options.Expires, 0).Sub(now).Seconds())
		if remaining < maxAge { maxAge = remaining }
	}
	if maxAge < 0 { return 0 }
	return maxAge
}

func negotiateImageType(accept string, fallback bimg.ImageType) bimg.ImageType {
	quality := func(want string) float64 {
		best := 0.0
		for _, item := range strings.Split(accept, ",") {
			mediaType, params, err := mime.ParseMediaType(strings.TrimSpace(item))
			if err != nil || mediaType != want { continue }
			q := 1.0
			if raw, ok := params["q"]; ok {
				q, err = strconv.ParseFloat(raw, 64)
				if err != nil || q < 0 || q > 1 { q = 0 }
			}
			if q > best { best = q }
		}
		return best
	}
	avifQ, webpQ := quality("image/avif"), quality("image/webp")
	if avifQ > 0 && avifQ >= webpQ { return bimg.AVIF }
	if webpQ > 0 { return bimg.WEBP }
	return fallback
}

// signImageToken creates an authenticated, opaque token for a File Map.
func signImageToken(mapID uint, secret string, payload imageTokenPayload) (string, error) {
	if payload.Expires == 0 { return "", errors.New("expiry is required") }
	aead, err := imageTokenAEAD(secret)
	if err != nil { return "", err }
	raw, err := json.Marshal(payload)
	if err != nil { return "", err }
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil { return "", err }
	aad := []byte(fmt.Sprintf("%d", mapID))
	sealed := aead.Seal(nonce, nonce, raw, aad)
	return base64.RawURLEncoding.EncodeToString(sealed), nil
}
