package imageurl

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSignerProducesRelayCompatibleOpaqueToken(t *testing.T) {
	secret := []byte(strings.Repeat("s", 32))
	signer := Signer{FileMapID: 42, Secret: secret}
	params := Params{
		Preset: "avatar", Width: 400, Height: 400, Quality: 82, Format: "webp",
		Fit: "cover", Position: "smart", Expires: time.Now().Add(5 * time.Minute).Unix(),
	}
	token, err := signer.Sign(params)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		t.Fatalf("token is not raw base64url: %v", err)
	}
	key := sha256.Sum256(secret)
	block, err := aes.NewCipher(key[:])
	if err != nil {
		t.Fatal(err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	nonce, ciphertext := encoded[:aead.NonceSize()], encoded[aead.NonceSize():]
	raw, err := aead.Open(nil, nonce, ciphertext, []byte("42"))
	if err != nil {
		t.Fatalf("server-compatible AAD/decryption failed: %v", err)
	}
	var got Params
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.Width != params.Width || got.Height != params.Height || got.Quality != params.Quality ||
		got.Format != params.Format || got.Fit != params.Fit || got.Position != params.Position ||
		got.Preset != params.Preset || got.Expires != params.Expires {
		t.Fatalf("payload mismatch: got %+v, want %+v", got, params)
	}
	if _, err := aead.Open(nil, nonce, ciphertext, []byte("43")); err == nil {
		t.Fatal("token must be bound to its File Map ID")
	}
}

func TestSignerURL(t *testing.T) {
	signer := Signer{FileMapID: 7, Secret: []byte(strings.Repeat("x", 32))}
	got, err := signer.URL("https://cdn.example.test/images/a.jpg", Params{
		Width: 128, Height: 128, Fit: "cover",
		Expires: time.Now().Add(time.Minute).Unix(),
	})
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	if len(u.Query()) != 1 || u.Query().Get("t") == "" {
		t.Fatalf("expected exactly one t parameter, got %q", u.RawQuery)
	}
}

func TestSignerRejectsInvalidInput(t *testing.T) {
	signer := Signer{FileMapID: 1, Secret: []byte(strings.Repeat("x", 32))}
	validExpiry := time.Now().Add(time.Minute).Unix()
	cases := []Params{
		{Expires: validExpiry, Width: 5000},
		{Expires: validExpiry, Width: 100, Fit: "cover"},
		{Expires: validExpiry, Width: 100, Position: "top"},
		{Expires: time.Now().Add(-time.Minute).Unix()},
		{Expires: time.Now().Add(31 * 24 * time.Hour).Unix()},
	}
	for i, params := range cases {
		if _, err := signer.Sign(params); err == nil {
			t.Errorf("case %d: expected invalid params to fail: %+v", i, params)
		}
	}
	if _, err := (Signer{FileMapID: 1, Secret: []byte("short")}).Sign(Params{Expires: validExpiry}); err == nil {
		t.Fatal("short secrets must be rejected")
	}
}

func TestSignerURLRejectsExistingQueryAndNonHTTPURL(t *testing.T) {
	signer := Signer{FileMapID: 1, Secret: []byte(strings.Repeat("x", 32))}
	params := Params{Expires: time.Now().Add(time.Minute).Unix()}
	for _, raw := range []string{"https://cdn.example.test/a.jpg?download=1", "https://cdn.example.test/a.jpg#fragment", "file:///tmp/a.jpg"} {
		if _, err := signer.URL(raw, params); err == nil {
			t.Errorf("expected %q to be rejected", raw)
		}
	}
}
