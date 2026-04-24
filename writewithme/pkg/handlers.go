package pkg

import (
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func (s *service) home() gin.HandlerFunc {
	return func(c *gin.Context) {
		username, _ := getCurrentUsername(c)
		user, _ := getCurrentUser(c)

		// Load user's documents for home page
		documents, err := s.documentRepository.ListUserDocuments(user.ID)
		if err != nil {
			s.logger.Error().Err(err).Msg("failed to list documents on home page")
			documents = []Document{} // Empty list on error
		}

		data := map[string]any{
			"Title":     "All Projects - WriteWithMe",
			"Active":    "home",
			"BasePath":  s.basePath,
			"Username":  username,
			"User":      user,
			"Documents": documents,
		}
		s.renderTemplate(c, "home", data)
	}
}

func (s *service) about() gin.HandlerFunc {
	return func(c *gin.Context) {
		username, _ := getCurrentUsername(c)
		user, _ := getCurrentUser(c)

		data := map[string]any{
			"Title":    "About - WriteWithMe",
			"Active":   "about",
			"BasePath": s.basePath,
			"Username": username,
			"User":     user,
		}
		s.renderTemplate(c, "about", data)
	}
}

// GET: show login page
func (s *service) loginGet() gin.HandlerFunc {
	return func(c *gin.Context) {
		// If already logged in, redirect to home
		if username, err := c.Cookie("session_user"); err == nil && username != "" {
			_, err := s.userRepository.GetUserByUsername(username)
			if err == nil {
				c.Redirect(http.StatusSeeOther, s.basePath+"/")
				return
			}
		}

		data := map[string]any{
			"Title":    "Login - WriteWithMe",
			"Active":   "login",
			"Flash":    c.Query("msg"),
			"BasePath": s.basePath,
		}
		s.renderTemplate(c, "login", data)
	}
}

// POST: process login
func (s *service) loginPost() gin.HandlerFunc {
	return func(c *gin.Context) {
		username := c.PostForm("username")
		password := c.PostForm("password")

		if username == "" || password == "" {
			c.Redirect(http.StatusSeeOther, s.basePath+"/login?msg="+url.QueryEscape("missing fields"))
			return
		}

		// Get user from database
		user, err := s.userRepository.GetUserByUsername(username)
		if err != nil {
			c.Redirect(http.StatusSeeOther, s.basePath+"/login?msg="+url.QueryEscape("invalid credentials"))
			return
		}

		// Verify password
		if err := bcrypt.CompareHashAndPassword(user.Password, []byte(password)); err != nil {
			c.Redirect(http.StatusSeeOther, s.basePath+"/login?msg="+url.QueryEscape("invalid credentials"))
			return
		}

		// Update last login
		_ = s.userRepository.UpdateLastLogin(username)

		// create cookie (1 hour)
		c.SetCookie("session_user", username, 3600, "/", "", false, true) // set Secure: true in prod
		c.Redirect(http.StatusSeeOther, s.basePath+"/")
	}
}

// GET: show signup page
func (s *service) signupGet() gin.HandlerFunc {
	return func(c *gin.Context) {
		// If already logged in, redirect to home
		if username, err := c.Cookie("session_user"); err == nil && username != "" {
			_, err := s.userRepository.GetUserByUsername(username)
			if err == nil {
				c.Redirect(http.StatusSeeOther, s.basePath+"/")
				return
			}
		}

		data := map[string]any{
			"Title":    "Sign up - WriteWithMe",
			"Active":   "signup",
			"Flash":    c.Query("msg"),
			"BasePath": s.basePath,
		}
		s.renderTemplate(c, "signup", data)
	}
}

// POST: process signup form
func (s *service) signupPost() gin.HandlerFunc {
	return func(c *gin.Context) {
		fullname := c.PostForm("fullname")
		email := c.PostForm("email")
		username := c.PostForm("username")
		password := c.PostForm("password")

		// basic validation
		if username == "" || password == "" || email == "" || fullname == "" {
			c.Redirect(http.StatusSeeOther, s.basePath+"/signup?msg="+url.QueryEscape("missing fields"))
			return
		}
		if len(password) < 6 {
			c.Redirect(http.StatusSeeOther, s.basePath+"/signup?msg="+url.QueryEscape("password too short"))
			return
		}

		// check duplicate username
		exists, err := s.userRepository.UserExists(username)
		if err != nil {
			s.logger.Error().Err(err).Msg("failed to check user existence")
			c.String(http.StatusInternalServerError, "internal error")
			return
		}
		if exists {
			c.Redirect(http.StatusSeeOther, s.basePath+"/signup?msg="+url.QueryEscape("username already exists"))
			return
		}

		// check duplicate email
		emailExists, err := s.userRepository.EmailExists(email)
		if err != nil {
			s.logger.Error().Err(err).Msg("failed to check email existence")
			c.String(http.StatusInternalServerError, "internal error")
			return
		}
		if emailExists {
			c.Redirect(http.StatusSeeOther, s.basePath+"/signup?msg="+url.QueryEscape("email already registered"))
			return
		}

		// create password hash
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			s.logger.Error().Err(err).Msg("failed to hash password")
			c.String(http.StatusInternalServerError, "internal error")
			return
		}

		// save to database
		_, err = s.userRepository.CreateUser(username, email, fullname, hash)
		if err != nil {
			s.logger.Error().Err(err).Msg("failed to create user")
			c.String(http.StatusInternalServerError, "internal error")
			return
		}

		// set session cookie
		c.SetCookie("session_user", username, 3600, "/", "", false, true)
		c.Redirect(http.StatusSeeOther, s.basePath+"/")
	}
}

// GET: logout user
func (s *service) logout() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Clear session cookie
		c.SetCookie("session_user", "", -1, "/", "", false, true)
		c.Redirect(http.StatusSeeOther, s.basePath+"/login?msg="+url.QueryEscape("logged out successfully"))
	}
}

// GET: list all documents
func (s *service) documentsGet() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, _ := getCurrentUser(c)
		username, _ := getCurrentUsername(c)

		documents, err := s.documentRepository.ListUserDocuments(user.ID)
		if err != nil {
			s.logger.Error().Err(err).Msg("failed to list documents")
			c.String(http.StatusInternalServerError, "internal error")
			return
		}

		data := map[string]any{
			"Title":     "My Documents - WriteWithMe",
			"Active":    "documents",
			"BasePath":  s.basePath,
			"Username":  username,
			"User":      user,
			"Documents": documents,
		}
		s.renderTemplate(c, "documents", data)
	}
}

// GET: show create document form
func (s *service) documentCreateGet() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, _ := getCurrentUser(c)
		username, _ := getCurrentUsername(c)

		data := map[string]any{
			"Title":    "Create Document - WriteWithMe",
			"Active":   "documents",
			"BasePath": s.basePath,
			"Username": username,
			"User":     user,
		}
		s.renderTemplate(c, "document-create", data)
	}
}

// POST: create a new document
func (s *service) documentCreatePost() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, _ := getCurrentUser(c)

		title := c.PostForm("title")
		content := c.PostForm("content")
		isPublic := c.PostForm("is_public") == "on"

		if title == "" {
			title = "Untitled Document"
		}

		doc, err := s.documentRepository.CreateDocument(title, content, user.ID, isPublic)
		if err != nil {
			s.logger.Error().Err(err).Msg("failed to create document")
			c.String(http.StatusInternalServerError, "internal error")
			return
		}

		c.Redirect(http.StatusSeeOther, s.basePath+"/documents/"+doc.ID+"/edit")
	}
}

// GET: view/edit document
func (s *service) documentEditGet() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, _ := getCurrentUser(c)
		username, _ := getCurrentUsername(c)
		docID := c.Param("id")

		doc, err := s.documentRepository.GetDocument(docID)
		if err != nil {
			s.logger.Error().Err(err).Msg("failed to get document")
			c.String(http.StatusNotFound, "document not found")
			return
		}

		// Check if user has access (owner or collaborator)
		if doc.OwnerID != user.ID {
			// TODO: Check if user is a collaborator
			c.String(http.StatusForbidden, "access denied")
			return
		}

		data := map[string]any{
			"Title":    doc.Title + " - WriteWithMe",
			"Active":   "documents",
			"BasePath": s.basePath,
			"Username": username,
			"User":     user,
			"Document": doc,
		}
		s.renderTemplate(c, "document-edit", data)
	}
}

// POST: save document
func (s *service) documentSavePost() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, _ := getCurrentUser(c)
		docID := c.Param("id")

		title := c.PostForm("title")
		content := c.PostForm("content")

		doc, err := s.documentRepository.GetDocument(docID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "document not found"})
			return
		}

		// Check if user has access
		if doc.OwnerID != user.ID {
			// TODO: Check if user is a collaborator with edit permission
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
			return
		}

		err = s.documentRepository.UpdateDocument(docID, title, content, user.ID)
		if err != nil {
			s.logger.Error().Err(err).Msg("failed to update document")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"success": true})
	}
}

// DELETE: delete document
func (s *service) documentDeletePost() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, _ := getCurrentUser(c)
		docID := c.Param("id")

		doc, err := s.documentRepository.GetDocument(docID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "document not found"})
			return
		}

		// Only owner can delete
		if doc.OwnerID != user.ID {
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
			return
		}

		err = s.documentRepository.DeleteDocument(docID)
		if err != nil {
			s.logger.Error().Err(err).Msg("failed to delete document")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"success": true})
	}
}
