package filemap

import (
	"net/http"
	"crypto/subtle"
	"os"
	"strconv"
	"strings"
	"github.com/gin-gonic/gin"
)
type SnapshotReloader interface{ Reload(*Store) error; Version() uint64 }
type API struct{store *Store;snapshot SnapshotReloader;adminToken string}
func NewAPI(store *Store,snapshot SnapshotReloader)*API{return &API{store:store,snapshot:snapshot,adminToken:os.Getenv("RELAY_ADMIN_TOKEN")}}
func(a *API)Register(r *gin.Engine){
	api:=r.Group("/api/v1");api.Use(a.limitBody(),a.adminAuth())
	api.GET("/file-maps",a.list);api.POST("/file-maps",a.create);api.PUT("/file-maps/:id",a.update);api.DELETE("/file-maps/:id",a.delete)
	api.POST("/reload",a.reload)
}
func(a *API)limitBody()gin.HandlerFunc{return func(c *gin.Context){
	if c.Request.Body!=nil{c.Request.Body=http.MaxBytesReader(c.Writer,c.Request.Body,1<<20)}
	c.Next()
}}
func(a *API)adminAuth()gin.HandlerFunc{return func(c *gin.Context){
	if a.adminToken==""{c.AbortWithStatusJSON(503,gin.H{"error":"RELAY_ADMIN_TOKEN is not configured"});return}
	authorization:=c.GetHeader("Authorization")
	provided:=""
	if strings.HasPrefix(authorization,"Bearer "){provided=strings.TrimPrefix(authorization,"Bearer ")}
	if len(provided)!=len(a.adminToken)||subtle.ConstantTimeCompare([]byte(provided),[]byte(a.adminToken))!=1{c.AbortWithStatusJSON(401,gin.H{"error":"unauthorized"});return}
	c.Next()
}}
func(a *API)list(c *gin.Context){rows,err:=a.store.List();if err!=nil{c.JSON(500,gin.H{"error":"database error"});return};out:=make([]Public,0,len(rows));for _,m:=range rows{out=append(out,m.ToPublic())};c.JSON(200,gin.H{"items":out,"runtime_version":a.snapshot.Version()})}
func(a *API)create(c *gin.Context){var in Input;if err:=c.ShouldBindJSON(&in);err!=nil{c.JSON(400,gin.H{"error":err.Error()});return};m,err:=a.store.Create(in);if err!=nil{c.JSON(400,gin.H{"error":err.Error()});return};if err=a.snapshot.Reload(a.store);err!=nil{c.JSON(500,gin.H{"error":"saved but runtime reload failed"});return};c.JSON(201,m.ToPublic())}
func(a *API)update(c *gin.Context){id,err:=strconv.ParseUint(c.Param("id"),10,32);if err!=nil{c.JSON(400,gin.H{"error":"invalid id"});return};var in Input;if err=c.ShouldBindJSON(&in);err!=nil{c.JSON(400,gin.H{"error":err.Error()});return};m,err:=a.store.Update(uint(id),in);if err!=nil{c.JSON(400,gin.H{"error":err.Error()});return};if err=a.snapshot.Reload(a.store);err!=nil{c.JSON(500,gin.H{"error":"saved but runtime reload failed"});return};c.JSON(200,m.ToPublic())}
func(a *API)delete(c *gin.Context){id,err:=strconv.ParseUint(c.Param("id"),10,32);if err!=nil{c.JSON(400,gin.H{"error":"invalid id"});return};if err=a.store.Delete(uint(id));err!=nil{c.JSON(404,gin.H{"error":"mapping not found"});return};if err=a.snapshot.Reload(a.store);err!=nil{c.JSON(500,gin.H{"error":"deleted but runtime reload failed"});return};c.Status(http.StatusNoContent)}
func(a *API)reload(c *gin.Context){if err:=a.snapshot.Reload(a.store);err!=nil{c.JSON(500,gin.H{"error":"reload failed"});return};c.JSON(200,gin.H{"runtime_version":a.snapshot.Version()})}
