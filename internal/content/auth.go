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
func authorize(m filemap.Model,r *http.Request,resource string)error{
	if m.AuthMode==""||m.AuthMode=="none"{return nil}
	token:=strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"),"Bearer "));if token==""{return errors.New("missing bearer token")}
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
