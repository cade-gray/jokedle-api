package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// AuthenticateToken middleware that validates bearer tokens against the tokens
// table, and lets through only admins (users.is_admin). auth_db is shared with
// admin-site-api, where anyone can now make an account with Google; those
// accounts are not admins and must not edit jokes. The column comes from
// admin-site-api's db/migrations/003_user_admin_flag.sql, which has to run
// before this code deploys.
func AuthenticateToken(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		// Check Bearer format
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header must start with Bearer"})
			c.Abort()
			return
		}

		// Extract token string (no UUID validation needed - VARCHAR(45))
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token required"})
			c.Abort()
			return
		}

		// Get user from custom header
		user := c.GetHeader("X-User")
		if user == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "X-User header required"})
			c.Abort()
			return
		}

		// Validate token-user combination
		if !isValidTokenForUser(db, tokenString, user) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token for user"})
			c.Abort()
			return
		}

		if !isAdmin(db, user) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admins only"})
			c.Abort()
			return
		}

		// Store in context
		c.Set("user", user)
		c.Set("token", tokenString)

		c.Next()
	}
}

// isValidTokenForUser validates if the token is valid for the given user using the tokens table
func isValidTokenForUser(db *gorm.DB, token string, user string) bool {
	var count int64

	// Simple validation query against tokens table only
	err := db.Raw(`
        SELECT COUNT(*) 
        FROM tokens 
        WHERE token = ? 
          AND username = ?
    `, token, user).Scan(&count).Error

	if err != nil {
		return false
	}

	return count > 0
}

// isAdmin reports whether user has users.is_admin set. Any error (including
// the column not existing yet) counts as no.
func isAdmin(db *gorm.DB, user string) bool {
	var admin bool
	err := db.Raw("SELECT is_admin FROM users WHERE username = ?", user).Scan(&admin).Error
	return err == nil && admin
}
