package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Needs TEST_AUTH_DSN: an auth_db with users.is_admin (admin-site-api's
// db/dev-init), or the test is skipped.
func TestAuthenticateTokenAdminsOnly(t *testing.T) {
	dsn := os.Getenv("TEST_AUTH_DSN")
	if dsn == "" {
		t.Skip("TEST_AUTH_DSN not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	cleanup := func() {
		db.Exec("DELETE FROM tokens WHERE username IN ('mw_admin', 'mw_regular')")
		db.Exec("DELETE FROM users WHERE username IN ('mw_admin', 'mw_regular')")
	}
	cleanup()
	t.Cleanup(cleanup)
	db.Exec("INSERT INTO users (username, password, is_admin) VALUES ('mw_admin', 'x', true), ('mw_regular', '', false)")
	db.Exec("INSERT INTO tokens (username, token) VALUES ('mw_admin', 'mw-admin-token'), ('mw_regular', 'mw-regular-token')")

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/protected", AuthenticateToken(db), func(c *gin.Context) { c.Status(http.StatusOK) })

	cases := []struct {
		name, token, user string
		want              int
	}{
		{"admin", "mw-admin-token", "mw_admin", http.StatusOK},
		{"regular account", "mw-regular-token", "mw_regular", http.StatusForbidden},
		{"someone else's token", "mw-regular-token", "mw_admin", http.StatusUnauthorized},
		{"unknown token", "nope", "mw_admin", http.StatusUnauthorized},
	}
	for _, tc := range cases {
		req := httptest.NewRequest("GET", "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+tc.token)
		req.Header.Set("X-User", tc.user)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s: status %d, want %d", tc.name, rec.Code, tc.want)
		}
	}
}
