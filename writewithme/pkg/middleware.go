package pkg

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// authMiddleware checks if user is authenticated via session cookie
func (s *service) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get session cookie
		username, err := c.Cookie("session_user")
		if err != nil || username == "" {
			// Not authenticated - redirect to login
			c.Redirect(http.StatusSeeOther, s.basePath+"/login")
			c.Abort()
			return
		}

		// Verify user exists in database
		user, err := s.userRepository.GetUserByUsername(username)
		if err != nil {
			// User no longer exists - clear cookie and redirect
			c.SetCookie("session_user", "", -1, "/", "", false, true)
			c.Redirect(http.StatusSeeOther, s.basePath+"/login")
			c.Abort()
			return
		}

		// Set user in context for handlers to use
		c.Set("username", username)
		c.Set("user", user)
		c.Next()
	}
}

// getCurrentUser retrieves the authenticated user from context
func getCurrentUser(c *gin.Context) (*User, bool) {
	val, exists := c.Get("user")
	if !exists {
		return nil, false
	}
	user, ok := val.(*User)
	return user, ok
}

// getCurrentUsername retrieves the authenticated username from context
func getCurrentUsername(c *gin.Context) (string, bool) {
	val, exists := c.Get("username")
	if !exists {
		return "", false
	}
	username, ok := val.(string)
	return username, ok
}
