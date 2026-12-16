package content

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mgl-pub/relay-engine/internal/filemap"
)
type authResponse struct{Authenticated bool `json:"authenticated"`;Subject string `json:"subject"`}
func extractToken(m filemap.Model, r *http.Request) (string, error) {
	var token string
	switch m.TokenSource {
	case "", "bearer":
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") { return "", errors.New("missing bearer token") }
		token = parts[1]
	case "header":
		token = strings.TrimSpace(r.Header.Get(m.TokenHeader))
		if strings.HasPrefix(strings.ToLower(token), "bearer ") { parts := strings.Fields(token); if len(parts) != 2 { return "", errors.New("invalid token header") }; token = parts[1] }
	case "cookie":
		cookie, err := r.Cookie(m.TokenCookie)
		if err != nil { return "", errors.New("missing authentication cookie") }
		token = strings.TrimSpace(cookie.Value)
	default:
		return "", errors.New("unsupported token source")
	}
	if token == "" { return "", errors.New("missing authentication token") }
	if len(token) > 16<<10 { return "", errors.New("authentication token exceeds 16 KiB") }
	return token, nil
}
func authorize(m filemap.Model,r *http.Request,resource string)error{
	if m.AuthMode==""||m.AuthMode=="none"{return nil}
	token, tokenErr := extractToken(m, r)
	if tokenErr != nil { return tokenErr }
	switch m.AuthMode{
	case "jwt":
		claims:=jwt.MapClaims{}
		opts:=[]jwt.ParserOption{jwt.WithExpirationRequired()}
		if m.JWTIssuer!=""{opts=append(opts,jwt.WithIssuer(m.JWTIssuer))}
		if m.JWTAudience!=""{opts=append(opts,jwt.WithAudience(m.JWTAudience))}
		parsed,err:=jwt.ParseWithClaims(token,claims,func(t *jwt.Token)(any,error){
			switch t.Method.Alg(){case "HS256","HS384","HS512":default:return nil,errors.New("unsupported signing algorithm")}
			return []byte(m.JWTSecret),nil
		},opts...)
		if err!=nil||!parsed.Valid{return errors.New("invalid token")};return nil
	case "remote":
		body,_:=json.Marshal(map[string]string{"token":token,"path":resource,"method":r.Method})
		ctx,cancel:=context.WithTimeout(r.Context(),4*time.Second);defer cancel()
		req,err:=http.NewRequestWithContext(ctx,http.MethodPost,m.RemoteAuthURL,bytes.NewReader(body));if err!=nil{return err}
		req.Header.Set("Content-Type","application/json")
		resp,err:=(&http.Client{Timeout:4*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}).Do(req)
		if err!=nil{return errors.New("authentication service unavailable")};defer resp.Body.Close()
		if resp.StatusCode<200||resp.StatusCode>=300{return errors.New("authentication rejected")}
		data,err:=io.ReadAll(io.LimitReader(resp.Body,64<<10));if err!=nil{return errors.New("invalid authentication response")}
		var result authResponse;if json.Unmarshal(data,&result)!=nil||!result.Authenticated{return errors.New("authentication rejected")};return nil
	default:return errors.New("unsupported authentication mode")
	}
}
