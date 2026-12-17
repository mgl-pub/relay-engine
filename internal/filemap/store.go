package filemap

import (
	"errors"
	"net/url"
	"path"
	"strings"
	"gorm.io/gorm"
)

type Store struct{ db *gorm.DB }
func NewStore(db *gorm.DB)*Store{return &Store{db:db}}
func(s *Store)List()([]Model,error){var rows []Model;err:=s.db.Order("path_prefix asc").Find(&rows).Error;return rows,err}
func(s *Store)Get(id uint)(Model,error){var row Model;err:=s.db.First(&row,id).Error;return row,err}
func(s *Store)Create(in Input)(Model,error){m,err:=fromInput(in,Model{});if err!=nil{return m,err};err=s.db.Create(&m).Error;return m,err}
func(s *Store)Update(id uint,in Input)(Model,error){
	old,err:=s.Get(id);if err!=nil{return old,err};m,err:=fromInput(in,old);if err!=nil{return m,err}
	if in.JWTSecret==""{m.JWTSecret=old.JWTSecret};if in.ImageSigningSecret==""{m.ImageSigningSecret=old.ImageSigningSecret}
	err=s.db.Model(&old).Select("*").Omit("id","created_at").Updates(&m).Error
	if err!=nil{return old,err};return s.Get(id)
}
func(s *Store)Delete(id uint)error{return s.db.Delete(&Model{},id).Error}
func fromInput(in Input,old Model)(Model,error){
	m:=old;m.Name=strings.TrimSpace(in.Name)
	p:=strings.TrimSpace(in.PathPrefix)
	if p==""||p=="/"{m.PathPrefix="/"}else{m.PathPrefix="/"+strings.Trim(p,"/")+"/"}
	if err:=validatePathPrefix(m.PathPrefix);err!=nil{return m,err}
	if len(m.Name)>120{return m,errors.New("name exceeds 120 characters")}
	if len(m.PathPrefix)>512{return m,errors.New("path_prefix exceeds 512 characters")}
	m.SourceType=strings.ToLower(strings.TrimSpace(in.SourceType));m.BackendURL=strings.TrimSpace(in.BackendURL);m.LocalRoot=strings.TrimSpace(in.LocalRoot)
	m.AuthMode=strings.ToLower(strings.TrimSpace(in.AuthMode));m.TokenSource=strings.ToLower(strings.TrimSpace(in.TokenSource));m.TokenHeader=strings.TrimSpace(in.TokenHeader);m.TokenCookie=strings.TrimSpace(in.TokenCookie);m.JWTIssuer=strings.TrimSpace(in.JWTIssuer);m.JWTAudience=strings.TrimSpace(in.JWTAudience)
	m.RemoteAuthURL=strings.TrimSpace(in.RemoteAuthURL);m.ImageEnabled=in.ImageEnabled
	m.ImageFormat=strings.ToLower(strings.TrimSpace(in.ImageFormat));if m.ImageFormat==""{m.ImageFormat="original"}
	m.ImageQuality=in.ImageQuality;if m.ImageQuality==0{m.ImageQuality=82}
	if len(in.ImageSigningSecret)>128{return m,errors.New("image_signing_secret exceeds 128 characters")};if in.ImageSigningSecret!=""&&len(in.ImageSigningSecret)<32{return m,errors.New("image_signing_secret must be at least 32 characters")};if in.ImageSigningSecret!=""{m.ImageSigningSecret=in.ImageSigningSecret}
	if in.ImageStripMetadata != nil { m.ImageStripMetadata = *in.ImageStripMetadata } else if old.ID == 0 { m.ImageStripMetadata = true }
	if in.ImageAllowedFormats != nil {
		allowed, err := validateImageAllowedFormats(in.ImageAllowedFormats)
		if err != nil { return m, err }
		m.ImageAllowedFormats = allowed
	} else if old.ID == 0 {
		m.ImageAllowedFormats = DefaultImageAllowedFormats()
	}
	if in.ImagePresets != nil {
		presets, err := validateImagePresets(in.ImagePresets)
		if err != nil { return m, err }
		m.ImagePresets = presets
	} else if old.ID == 0 {
		m.ImagePresets = DefaultImagePresets()
	}
	if m.ImageQuality<1||m.ImageQuality>100{return m,errors.New("image_quality must be between 1 and 100")}
	switch m.ImageFormat{case "original","auto","webp","avif","jpeg","png":default:return m,errors.New("image_format must be original, auto, webp, avif, jpeg, or png") }
	if len(m.TokenHeader)>128||len(m.TokenCookie)>128{return m,errors.New("token header or cookie name exceeds 128 characters")}
	if len(in.JWTSecret)>2048||len(m.JWTSecret)>2048{return m,errors.New("jwt_secret exceeds 2048 characters")}
	if len(m.JWTIssuer)>512||len(m.JWTAudience)>512{return m,errors.New("jwt issuer or audience exceeds 512 characters")}
	if in.Enabled!=nil{m.Enabled=*in.Enabled}else if old.ID==0{m.Enabled=true}
	if m.Name==""{return m,errors.New("name is required")}
	if strings.Contains(m.PathPrefix,"..")||strings.ContainsAny(m.PathPrefix,"?#"){return m,errors.New("invalid path prefix")}
	switch m.SourceType{
	case "http":
		if err:=validateHTTPURL(m.BackendURL);err!=nil{return m,errors.New("backend_url must be an absolute http or https URL without userinfo or fragment")}
		if len(m.BackendURL)>2048{return m,errors.New("backend_url exceeds 2048 characters")}
		m.LocalRoot=""
	case "local":
		if m.LocalRoot==""||!path.IsAbs(m.LocalRoot){return m,errors.New("local_root must be an absolute path")}
		if len(m.LocalRoot)>2048{return m,errors.New("local_root exceeds 2048 characters")}
		m.BackendURL=""
	default:return m,errors.New("source_type must be http or local")
	}
	if m.TokenSource == "" { m.TokenSource = "bearer" }
	switch m.AuthMode{
	case "","none":m.AuthMode="none";m.JWTSecret="";m.TokenSource="bearer";m.TokenHeader="";m.TokenCookie=""
	case "jwt":if err:=validateTokenSource(&m);err!=nil{return m,err};if in.JWTSecret!=""{m.JWTSecret=in.JWTSecret}else if old.JWTSecret==""{return m,errors.New("jwt_secret is required for jwt authentication")}
	case "remote":
		if err:=validateTokenSource(&m);err!=nil{return m,err}
		m.JWTSecret=""
		if err:=validateHTTPURL(m.RemoteAuthURL);err!=nil{return m,errors.New("remote_auth_url must be an absolute http or https URL without userinfo or fragment")}
		if len(m.RemoteAuthURL)>2048{return m,errors.New("remote_auth_url exceeds 2048 characters")}
	default:return m,errors.New("auth_mode must be none, jwt, or remote")
	}
	return m,nil
}
func validateHTTPURL(raw string) error {
	u,err:=url.Parse(strings.TrimSpace(raw))
	if err!=nil{return err}
	if (u.Scheme!="http"&&u.Scheme!="https")||u.Host==""||u.Hostname()==""||u.User!=nil||u.Fragment!=""||u.Opaque!=""{return errors.New("invalid HTTP URL")}
	return nil
}
func validatePathPrefix(prefix string) error {
	if prefix=="/"{return nil}
	if strings.ContainsAny(prefix,"\\\\?#%")||strings.Contains(prefix,"//"){return errors.New("path_prefix contains an invalid character or repeated slash")}
	for _,part:=range strings.Split(strings.Trim(prefix,"/"),"/"){
		if part==""||part=="."||part==".."{return errors.New("path_prefix contains an invalid segment")}
		for _,r:=range part{if r<0x21||r==0x7f{return errors.New("path_prefix contains a control or whitespace character")}}
	}
	return nil
}
func validateTokenSource(m *Model) error {
	switch m.TokenSource {
	case "bearer": m.TokenHeader = ""; m.TokenCookie = ""
	case "header": if !validHTTPToken(m.TokenHeader) { return errors.New("token_header must be a valid HTTP header name") }; m.TokenCookie = ""
	case "cookie": if !validHTTPToken(m.TokenCookie) { return errors.New("token_cookie must be a valid cookie name") }; m.TokenHeader = ""
	default: return errors.New("token_source must be bearer, header, or cookie")
	}
	return nil
}
func validHTTPToken(value string) bool {
	if value == "" { return false }
	for _, c := range value {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' { continue }
		return false
	}
	return true
}

func validateImageAllowedFormats(values []string) ([]string, error) {
	if len(values) == 0 || len(values) > 4 {
		return nil, errors.New("image_allowed_formats must contain between 1 and 4 formats")
	}
	seen := make(map[string]bool, len(values))
	result := make([]string, 0, len(values))
	for _, raw := range values {
		value := strings.ToLower(strings.TrimSpace(raw))
		switch value {
		case "jpeg", "png", "webp", "avif":
		default:
			return nil, errors.New("image_allowed_formats supports only jpeg, png, webp, and avif")
		}
		if seen[value] { return nil, errors.New("image_allowed_formats contains a duplicate") }
		seen[value] = true
		result = append(result, value)
	}
	return result, nil
}

func validateImagePresets(values []ImagePreset) ([]ImagePreset, error) {
	if len(values) > 32 { return nil, errors.New("image_presets cannot contain more than 32 presets") }
	seen := make(map[string]bool, len(values))
	result := make([]ImagePreset, 0, len(values))
	for _, preset := range values {
		preset.Name = strings.ToLower(strings.TrimSpace(preset.Name))
		if preset.Name == "" || len(preset.Name) > 40 { return nil, errors.New("image preset name must contain 1 to 40 characters") }
		for _, r := range preset.Name {
			if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_') {
				return nil, errors.New("image preset names may contain lowercase letters, numbers, hyphens, and underscores")
			}
		}
		if seen[preset.Name] { return nil, errors.New("image preset names must be unique") }
		seen[preset.Name] = true
		if preset.Width < 1 || preset.Height < 1 || preset.Width > 4096 || preset.Height > 4096 ||
			int64(preset.Width)*int64(preset.Height) > 16_000_000 {
			return nil, errors.New("image preset dimensions exceed the 4096px / 16MP limit")
		}
		if preset.Quality < 1 || preset.Quality > 100 { return nil, errors.New("image preset quality must be between 1 and 100") }
		switch preset.Format { case "original", "auto", "webp", "avif", "jpeg", "png": default: return nil, errors.New("image preset has an unsupported output format") }
		switch preset.Fit { case "inside", "contain", "cover", "fill", "outside": default: return nil, errors.New("image preset has an unsupported fit mode") }
		switch preset.Position { case "", "center", "top", "right", "bottom", "left", "smart": default: return nil, errors.New("image preset has an unsupported crop position") }
		if preset.Position != "" && preset.Fit != "cover" { return nil, errors.New("image preset position requires cover fit") }
		switch preset.Rotate { case 0, 90, 180, 270: default: return nil, errors.New("image preset rotation must be 0, 90, 180, or 270") }
		result = append(result, preset)
	}
	return result, nil
}
