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

		// Document routes
		protected.GET("/documents", s.documentsGet())
		protected.GET("/documents/new", s.documentCreateGet())
		protected.POST("/documents/new", s.documentCreatePost())
		protected.GET("/documents/:id/edit", s.documentEditGet())
		protected.POST("/documents/:id/save", s.documentSavePost())
		protected.POST("/documents/:id/delete", s.documentDeletePost())
	}
}
