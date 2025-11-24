package pkg

import (
	"github.com/gin-gonic/gin"
)

func (s *service) routes(r *gin.RouterGroup) {
	// Public routes (no authentication required)
	r.GET("/login", s.loginGet())
	r.POST("/login", s.loginPost())
	r.GET("/signup", s.signupGet())
	r.POST("/signup", s.signupPost())

	// Protected routes (authentication required)
	protected := r.Group("")
	protected.Use(s.authMiddleware())
	{
		protected.GET("/", s.home())
		protected.GET("/about", s.about())
		protected.GET("/logout", s.logout())
	}
}
