package filemap

import "testing"

func TestFromInputValidatesImageOutputSettings(t *testing.T) {
	base := Input{Name:"images",PathPrefix:"/images/",SourceType:"local",LocalRoot:"/srv/images",ImageEnabled:true,ImageFormat:"webp",ImageQuality:76}
	m,err:=fromInput(base,Model{});if err!=nil{t.Fatal(err)}
	if m.ImageFormat!="webp"||m.ImageQuality!=76{t.Fatalf("image settings not retained: %+v",m)}
	base.ImageFormat="gif";if _,err:=fromInput(base,Model{});err==nil{t.Fatal("unsupported image format must be rejected")}
	base.ImageFormat="avif";base.ImageQuality=101;if _,err:=fromInput(base,Model{});err==nil{t.Fatal("out-of-range quality must be rejected")}
}

func TestFromInputValidatesImageSecuritySettings(t *testing.T) {
	base := Input{Name:"images",PathPrefix:"/images/",SourceType:"local",LocalRoot:"/srv/images",ImageEnabled:true}
	m,err:=fromInput(base,Model{});if err!=nil{t.Fatal(err)}
	if !m.ImageStripMetadata { t.Fatal("metadata stripping must default to enabled") }
	base.ImageSigningSecret="short";if _,err:=fromInput(base,Model{});err==nil{t.Fatal("short image signing secret must be rejected")}
	base.ImageSigningSecret="01234567890123456789012345678901";if _,err:=fromInput(base,Model{});err!=nil{t.Fatalf("32-byte secret should be accepted: %v",err)}
	old:=Model{ID:9,ImageSigningSecret:"existing-secret-that-is-long-enough-123",ImageStripMetadata:false}
	updated,err:=fromInput(Input{Name:"images",PathPrefix:"/images/",SourceType:"local",LocalRoot:"/srv/images"},old);if err!=nil{t.Fatal(err)}
	if updated.ImageSigningSecret!=old.ImageSigningSecret||updated.ImageStripMetadata!=old.ImageStripMetadata{t.Fatal("omitted security settings must be preserved on update")}
}

func TestFromInputRejectsInvalidBackend(t *testing.T){
	_,err:=fromInput(Input{Name:"bad",PathPrefix:"/bad/",SourceType:"http",BackendURL:"file:///etc/passwd"},Model{})
	if err==nil{t.Fatal("expected invalid backend URL")}
}
func TestFromInputNormalizesPath(t *testing.T){
	m,err:=fromInput(Input{Name:"images",PathPrefix:"images",SourceType:"http",BackendURL:"http://localhost:9000",AuthMode:"none"},Model{})
	if err!=nil{t.Fatal(err)}
	if m.PathPrefix!="/images/"{t.Fatalf("unexpected prefix: %s",m.PathPrefix)}
}

func TestFromInputValidatesTokenSource(t *testing.T) {
	base := Input{
		Name: "private-assets",
		PathPrefix: "/private/",
		SourceType: "local",
		LocalRoot: "/srv/assets",
		AuthMode: "jwt",
		JWTSecret: "secret",
		TokenSource: "header",
		TokenHeader: "X-Access-Token",
	}
	m, err := fromInput(base, Model{})
	if err != nil {
		t.Fatalf("valid custom header configuration rejected: %v", err)
	}
	if m.TokenSource != "header" || m.TokenHeader != "X-Access-Token" {
		t.Fatalf("custom header configuration not retained: %+v", m)
	}

	base.TokenHeader = "Bad Header"
	if _, err := fromInput(base, Model{}); err == nil {
		t.Fatal("invalid HTTP header name must be rejected")
	}
}

func TestFromInputValidatesCookieTokenSource(t *testing.T) {
	in := Input{
		Name: "private-assets",
		PathPrefix: "/private/",
		SourceType: "local",
		LocalRoot: "/srv/assets",
		AuthMode: "remote",
		RemoteAuthURL: "https://auth.example.com/introspect",
		TokenSource: "cookie",
		TokenCookie: "access_token",
	}
	m, err := fromInput(in, Model{})
	if err != nil {
		t.Fatalf("valid cookie configuration rejected: %v", err)
	}
	if m.TokenSource != "cookie" || m.TokenCookie != "access_token" {
		t.Fatalf("cookie configuration not retained: %+v", m)
	}
}

func TestFromInputRejectsUnsafeUpstreamURLs(t *testing.T) {
	for _, raw := range []string{
		"http://user:password@example.com/assets",
		"https://example.com/assets#fragment",
		"file:///etc/passwd",
	} {
		_, err := fromInput(Input{Name:"assets",PathPrefix:"/assets/",SourceType:"http",BackendURL:raw},Model{})
		if err == nil { t.Errorf("expected URL %q to be rejected",raw) }
	}
}

func TestFromInputRejectsUnsafePathPrefixes(t *testing.T) {
	for _, prefix := range []string{
		"/assets//private/",
		"/assets/../private/",
		"/assets/%2e%2e/",
		"/assets\\private/",
		"/assets/with space/",
	} {
		_, err := fromInput(Input{Name:"assets",PathPrefix:prefix,SourceType:"http",BackendURL:"https://files.example.com"},Model{})
		if err == nil { t.Errorf("expected path prefix %q to be rejected",prefix) }
	}
}

func TestFromInputDefaultsAndValidatesImagePresetsAndFormats(t *testing.T) {
	base := Input{Name:"images", PathPrefix:"/images/", SourceType:"local", LocalRoot:"/srv/images", ImageEnabled:true}
	m, err := fromInput(base, Model{})
	if err != nil { t.Fatal(err) }
	if len(m.ImageAllowedFormats) != 4 || len(m.ImagePresets) != 3 {
		t.Fatalf("expected default formats and presets, got formats=%v presets=%v", m.ImageAllowedFormats, m.ImagePresets)
	}
	base.ImageAllowedFormats = []string{"jpeg", "gif"}
	if _, err := fromInput(base, Model{}); err == nil {
		t.Fatal("unsupported input formats must be rejected")
	}
	base.ImageAllowedFormats = []string{"webp", "png"}
	base.ImagePresets = []ImagePreset{{
		Name:"avatar", Width:256, Height:256, Quality:82,
		Format:"webp", Fit:"cover", Position:"smart",
	}}
	if _, err := fromInput(base, Model{}); err != nil {
		t.Fatalf("valid preset and format policy rejected: %v", err)
	}
	base.ImagePresets = []ImagePreset{
		{Name:"avatar", Width:256, Height:256, Quality:82, Format:"webp", Fit:"cover"},
		{Name:"avatar", Width:128, Height:128, Quality:82, Format:"webp", Fit:"cover"},
	}
	if _, err := fromInput(base, Model{}); err == nil {
		t.Fatal("duplicate preset names must be rejected")
	}
}
