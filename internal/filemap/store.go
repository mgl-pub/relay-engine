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
	if in.JWTSecret==""{m.JWTSecret=old.JWTSecret}
	err=s.db.Model(&old).Select("*").Omit("id","created_at").Updates(&m).Error
	if err!=nil{return old,err};return s.Get(id)
}
func(s *Store)Delete(id uint)error{return s.db.Delete(&Model{},id).Error}
func fromInput(in Input,old Model)(Model,error){
	m:=old;m.Name=strings.TrimSpace(in.Name);p:=strings.TrimSpace(in.PathPrefix);if p==""||p=="/"{m.PathPrefix="/"}else{m.PathPrefix="/"+strings.Trim(p,"/")+"/"}
	m.SourceType=strings.ToLower(strings.TrimSpace(in.SourceType));m.BackendURL=strings.TrimSpace(in.BackendURL);m.LocalRoot=strings.TrimSpace(in.LocalRoot)
	m.AuthMode=strings.ToLower(strings.TrimSpace(in.AuthMode));m.JWTIssuer=strings.TrimSpace(in.JWTIssuer);m.JWTAudience=strings.TrimSpace(in.JWTAudience)
	m.RemoteAuthURL=strings.TrimSpace(in.RemoteAuthURL);m.ImageEnabled=in.ImageEnabled
	if in.Enabled!=nil{m.Enabled=*in.Enabled}else if old.ID==0{m.Enabled=true}
	if m.Name==""{return m,errors.New("name is required")}
	if strings.Contains(m.PathPrefix,"..")||strings.ContainsAny(m.PathPrefix,"?#"){return m,errors.New("invalid path prefix")}
	switch m.SourceType{
	case "http":u,e:=url.Parse(m.BackendURL);if e!=nil||(u.Scheme!="http"&&u.Scheme!="https")||u.Host==""{return m,errors.New("backend_url must be an absolute http or https URL")};m.LocalRoot=""
	case "local":if m.LocalRoot==""||!path.IsAbs(m.LocalRoot){return m,errors.New("local_root must be an absolute path")};m.BackendURL=""
	default:return m,errors.New("source_type must be http or local")
	}
	switch m.AuthMode{
	case "","none":m.AuthMode="none";m.JWTSecret=""
	case "jwt":if in.JWTSecret!=""{m.JWTSecret=in.JWTSecret}else if old.JWTSecret==""{return m,errors.New("jwt_secret is required for jwt authentication")}
	case "remote":m.JWTSecret="";u,e:=url.Parse(m.RemoteAuthURL);if e!=nil||(u.Scheme!="http"&&u.Scheme!="https")||u.Host==""{return m,errors.New("remote_auth_url must be an absolute http or https URL")}
	default:return m,errors.New("auth_mode must be none, jwt, or remote")
	}
	return m,nil
}
