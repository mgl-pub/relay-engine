package filemap

import (
	"time"
)

type ImagePreset struct {
	Name string `json:"name"`
	Width int `json:"width"`
	Height int `json:"height"`
	Quality int `json:"quality"`
	Format string `json:"format"`
	Fit string `json:"fit"`
	Position string `json:"position,omitempty"`
	Rotate int `json:"rotate,omitempty"`
	Flip bool `json:"flip,omitempty"`
	Flop bool `json:"flop,omitempty"`
	Trim bool `json:"trim,omitempty"`
}

func DefaultImagePresets() []ImagePreset {
	return []ImagePreset{
		{Name:"avatar", Width:256, Height:256, Quality:82, Format:"webp", Fit:"cover", Position:"smart"},
		{Name:"thumbnail", Width:640, Height:360, Quality:82, Format:"webp", Fit:"cover", Position:"smart"},
		{Name:"card", Width:1200, Height:630, Quality:84, Format:"webp", Fit:"cover", Position:"smart"},
	}
}

func DefaultImageAllowedFormats() []string { return []string{"jpeg", "png", "webp", "avif"} }

type Model struct {
	ID uint `gorm:"primaryKey" json:"id"`
	Name string `gorm:"size:120;not null" json:"name"`
	PathPrefix string `gorm:"size:512;uniqueIndex;not null" json:"path_prefix"`
	SourceType string `gorm:"size:16;not null" json:"source_type"`
	BackendURL string `gorm:"size:2048" json:"backend_url,omitempty"`
	LocalRoot string `gorm:"size:2048" json:"local_root,omitempty"`
	AuthMode string `gorm:"size:16;not null;default:none" json:"auth_mode"`
	TokenSource string `gorm:"size:16;not null;default:bearer" json:"token_source"`
	TokenHeader string `gorm:"size:128" json:"token_header,omitempty"`
	TokenCookie string `gorm:"size:128" json:"token_cookie,omitempty"`
	JWTSecret string `gorm:"size:2048" json:"-"`
	JWTIssuer string `gorm:"size:512" json:"jwt_issuer,omitempty"`
	JWTAudience string `gorm:"size:512" json:"jwt_audience,omitempty"`
	RemoteAuthURL string `gorm:"size:2048" json:"remote_auth_url,omitempty"`
	ImageEnabled bool `gorm:"not null;default:false" json:"image_enabled"`
	ImageFormat string `gorm:"size:16;not null;default:original" json:"image_format"`
	ImageQuality int `gorm:"not null;default:82" json:"image_quality"`
	ImageSigningSecret string `gorm:"size:128" json:"-"`
	ImageStripMetadata bool `gorm:"not null;default:true" json:"image_strip_metadata"`
	ImageAllowedFormats []string `gorm:"serializer:json;type:text" json:"image_allowed_formats"`
	ImagePresets []ImagePreset `gorm:"serializer:json;type:text" json:"image_presets"`
	Enabled bool `gorm:"not null;default:true" json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
type Input struct {
	Name string `json:"name" binding:"required"`
	PathPrefix string `json:"path_prefix" binding:"required"`
	SourceType string `json:"source_type" binding:"required"`
	BackendURL string `json:"backend_url"`
	LocalRoot string `json:"local_root"`
	AuthMode string `json:"auth_mode"`
	TokenSource string `json:"token_source"`
	TokenHeader string `json:"token_header"`
	TokenCookie string `json:"token_cookie"`
	JWTSecret string `json:"jwt_secret"`
	JWTIssuer string `json:"jwt_issuer"`
	JWTAudience string `json:"jwt_audience"`
	RemoteAuthURL string `json:"remote_auth_url"`
	ImageEnabled bool `json:"image_enabled"`
	ImageFormat string `json:"image_format"`
	ImageQuality int `json:"image_quality"`
	ImageSigningSecret string `json:"image_signing_secret"`
	ImageStripMetadata *bool `json:"image_strip_metadata"`
	ImageAllowedFormats []string `json:"image_allowed_formats"`
	ImagePresets []ImagePreset `json:"image_presets"`
	Enabled *bool `json:"enabled"`
}
type Public struct {
	ID uint `json:"id"`
	Name string `json:"name"`
	PathPrefix string `json:"path_prefix"`
	SourceType string `json:"source_type"`
	BackendURL string `json:"backend_url,omitempty"`
	LocalRoot string `json:"local_root,omitempty"`
	AuthMode string `json:"auth_mode"`
	TokenSource string `json:"token_source"`
	TokenHeader string `json:"token_header,omitempty"`
	TokenCookie string `json:"token_cookie,omitempty"`
	JWTSecretConfigured bool `json:"jwt_secret_configured"`
	JWTIssuer string `json:"jwt_issuer,omitempty"`
	JWTAudience string `json:"jwt_audience,omitempty"`
	RemoteAuthURL string `json:"remote_auth_url,omitempty"`
	ImageEnabled bool `json:"image_enabled"`
	ImageFormat string `json:"image_format"`
	ImageQuality int `json:"image_quality"`
	ImageSigningSecretConfigured bool `json:"image_signing_secret_configured"`
	ImageStripMetadata bool `json:"image_strip_metadata"`
	ImageAllowedFormats []string `json:"image_allowed_formats"`
	ImagePresets []ImagePreset `json:"image_presets"`
	Enabled bool `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
func (m Model) ToPublic() Public {
	return Public{ID:m.ID,Name:m.Name,PathPrefix:m.PathPrefix,SourceType:m.SourceType,BackendURL:m.BackendURL,LocalRoot:m.LocalRoot,AuthMode:m.AuthMode,TokenSource:m.TokenSource,TokenHeader:m.TokenHeader,TokenCookie:m.TokenCookie,JWTSecretConfigured:m.JWTSecret!="",JWTIssuer:m.JWTIssuer,JWTAudience:m.JWTAudience,RemoteAuthURL:m.RemoteAuthURL,ImageEnabled:m.ImageEnabled,ImageFormat:m.ImageFormat,ImageQuality:m.ImageQuality,ImageSigningSecretConfigured:m.ImageSigningSecret!="",ImageStripMetadata:m.ImageStripMetadata,ImageAllowedFormats:m.ImageAllowedFormats,ImagePresets:m.ImagePresets,Enabled:m.Enabled,CreatedAt:m.CreatedAt,UpdatedAt:m.UpdatedAt}
}
