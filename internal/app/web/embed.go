package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed static
var assets embed.FS

func Handler() http.Handler {
	sub, _ := fs.Sub(assets, "static")
	files := http.FileServer(http.FS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path),"/")
		if name=="" { name="index.html" }
		if _,err:=fs.Stat(sub,name);err!=nil { r.URL.Path="/index.html" }
		files.ServeHTTP(w,r)
	})
}
