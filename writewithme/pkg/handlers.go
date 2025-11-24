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

		data := map[string]any{
			"Title":    "Home - WriteWithMe",
			"Active":   "home",
			"BasePath": s.basePath,
			"Username": username,
			"User":     user,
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
