package filemap

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAdminAuthRequiresBearerScheme(t *testing.T) {
	gin.SetMode(gin.TestMode)
	api := &API{adminToken: "secret-token"}
	router := gin.New()
	router.GET("/", api.adminAuth(), func(c *gin.Context) { c.Status(http.StatusNoContent) })

	for _, tc := range []struct {
		name string
		auth string
		want int
	}{
		{name: "valid bearer", auth: "Bearer secret-token", want: http.StatusNoContent},
		{name: "raw token rejected", auth: "secret-token", want: http.StatusUnauthorized},
		{name: "wrong scheme rejected", auth: "Basic secret-token", want: http.StatusUnauthorized},
		{name: "wrong token rejected", auth: "Bearer other", want: http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", tc.auth)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}
