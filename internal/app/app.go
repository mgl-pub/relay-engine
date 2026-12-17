package app

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mgl-pub/relay-engine/internal/app/web"
	"github.com/mgl-pub/relay-engine/internal/config"
	"github.com/mgl-pub/relay-engine/internal/content"
	"github.com/mgl-pub/relay-engine/internal/database"
	"github.com/mgl-pub/relay-engine/internal/filemap"
	"github.com/mgl-pub/relay-engine/internal/settings"
)

func Run() error {
	dataDir:=env("RELAY_DATA_DIR","./data")
	if err:=os.MkdirAll(dataDir,0750);err!=nil{return fmt.Errorf("create data directory: %w",err)}
	db,err:=database.Open(filepath.Join(dataDir,"relay.db"));if err!=nil{return err}
	store:=filemap.NewStore(db);snapshot:=config.NewSnapshot()
	if err=snapshot.Reload(store);err!=nil{return err}
	settingsStore := settings.NewStore(db)
	serviceSettings, err := settingsStore.Get()
	if err != nil { return fmt.Errorf("load service settings: %w", err) }
	contentHandler:=content.NewHandler(snapshot)
	if err = contentHandler.ConfigureCache(time.Duration(serviceSettings.CacheTTLSeconds)*time.Second, serviceSettings.CacheMaxBytes); err != nil {
		return fmt.Errorf("configure image cache: %w", err)
	}
	adminUI:=web.Handler()
	api:=filemap.NewAPI(store,snapshot,filemap.Options{Settings: settingsStore, Cache: contentHandler})
	gin.SetMode(env("GIN_MODE",gin.ReleaseMode))
	r:=gin.New();r.Use(gin.Recovery(),requestLogger())
	r.GET("/healthz",func(c *gin.Context){c.JSON(http.StatusOK,gin.H{"status":"ok","service":"relay-engine"})})
	api.Register(r)
	r.NoRoute(func(c *gin.Context){
		p:=c.Request.URL.Path
		if c.Request.Method==http.MethodGet&&(p=="/"||strings.HasPrefix(p,"/assets/")||p=="/favicon.ico"){adminUI.ServeHTTP(c.Writer,c.Request);return}
		contentHandler.ServeHTTP(c.Writer,c.Request)
	})
	addr:=env("RELAY_LISTEN",":8080");log.Printf("Relay Engine listening on %s",addr)
	server:=&http.Server{Addr:addr,Handler:r,ReadHeaderTimeout:10*time.Second,ReadTimeout:30*time.Second,IdleTimeout:90*time.Second,MaxHeaderBytes:1<<20}
	return server.ListenAndServe()
}
func env(key,fallback string)string{if v:=strings.TrimSpace(os.Getenv(key));v!=""{return v};return fallback}
func requestLogger()gin.HandlerFunc{return func(c *gin.Context){start:=time.Now();c.Next();log.Printf("%s %s %d %s",c.Request.Method,c.Request.URL.Path,c.Writer.Status(),time.Since(start).Round(time.Millisecond))}}
