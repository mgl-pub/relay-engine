package content

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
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
	Expires int64 `json:"e"`
}

type imageParams struct {
	Width int
	Height int
	Quality int
	Format string
	Fit string
	Position string
	Requested bool
}

func parseImageParams(m filemap.Model, r *http.Request) (imageParams, error) {
	params := imageParams{Quality: m.ImageQuality, Format: m.ImageFormat, Fit: "inside"}
	if params.Quality == 0 { params.Quality = 82 }
	if params.Format == "" { params.Format = "original" }
	if r.URL.RawQuery == "" { return params, nil }
	if len(r.URL.RawQuery) > maxImageTokenBytes { return params, errors.New("image token too large") }
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(query) != 1 || len(query["t"]) != 1 || query.Get("t") == "" {
		return params, errors.New("only one signed image token is accepted")
	}
	if len(m.ImageSigningSecret) < 32 { return params, errors.New("image signing is not configured") }

	parts := strings.Split(query.Get("t"), ".")
	if len(parts) != 2 { return params, errors.New("malformed image token") }
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil || len(payloadBytes) > 512 { return params, errors.New("malformed image token") }
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil { return params, errors.New("malformed image token") }
	mac := hmac.New(sha256.New, []byte(m.ImageSigningSecret))
	_, _ = mac.Write([]byte(strconv.FormatUint(uint64(m.ID), 10) + "." + parts[0]))
	if !hmac.Equal(signature, mac.Sum(nil)) { return params, errors.New("invalid image token signature") }

	var payload imageTokenPayload
	decoder := json.NewDecoder(strings.NewReader(string(payloadBytes)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&payload); err != nil { return params, errors.New("invalid image token payload") }
	if payload.Expires <= time.Now().Unix() || payload.Expires > time.Now().Add(maxImageTokenTTL).Unix() {
		return params, errors.New("image token expired or expiry too far in the future")
	}
	if payload.Width < 0 || payload.Height < 0 || payload.Width > 4096 || payload.Height > 4096 ||
		int64(payload.Width)*int64(payload.Height) > 16_777_216 || payload.Quality < 0 || payload.Quality > 100 {
		return params, errors.New("image token parameters out of range")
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
	if (params.Fit == "cover" || params.Fit == "fill") && (payload.Width == 0 || payload.Height == 0) {
		return params, errors.New("cover and fill require width and height")
	}
	if params.Position != "" && params.Fit != "cover" { return params, errors.New("crop position requires cover fit") }
	params.Width, params.Height = payload.Width, payload.Height
	if payload.Quality != 0 { params.Quality = payload.Quality }
	params.Requested = true
	return params, nil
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

// SignImageToken creates the canonical token used by backend applications.
// It is intentionally not exposed as a public HTTP endpoint.
func SignImageToken(mapID uint, secret string, payload imageTokenPayload) (string, error) {
	if len(secret) < 32 { return "", errors.New("signing secret must contain at least 32 characters") }
	if payload.Expires == 0 { return "", errors.New("expiry is required") }
	raw, err := json.Marshal(payload)
	if err != nil { return "", err }
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(fmt.Sprintf("%d.%s", mapID, encoded)))
	return encoded + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}
