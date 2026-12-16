package filemap

import "testing"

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
