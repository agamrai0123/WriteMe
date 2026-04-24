package pkg

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

func (s *service) renderTemplate(c *gin.Context, tmpl string, data interface{}) {
	var t *template.Template
	var err error

	if !s.isProduction {
		// Rebuild cache in dev mode for hot-reloading
		s.templateCache, err = createTemplateCache()
		if err != nil {
			log.Printf("cannot create template cache: %v", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}
	}

	t, ok := s.templateCache[tmpl+".page.tmpl"]
	if !ok {
		log.Printf("could not get template from cache: %s.page.tmpl", tmpl)
		log.Printf("available templates: %v", func() []string {
			keys := make([]string, 0, len(s.templateCache))
			for k := range s.templateCache {
				keys = append(keys, k)
			}
			return keys
		}())
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Template not found"})
		return
	}

	// Determine which template to execute based on the template name
	templateName := "base"
	if tmpl == "login" {
		templateName = "login-page"
	} else if tmpl == "signup" {
		templateName = "signup-page"
	}

	// Execute template
	c.Writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(c.Writer, templateName, data); err != nil {
		log.Printf("error executing template %s: %v", templateName, err)
		c.String(http.StatusInternalServerError, "Error rendering template: "+err.Error())
	}
}

func createTemplateCache() (map[string]*template.Template, error) {
	cache := map[string]*template.Template{}
	pages, err := filepath.Glob("../web/templates/*.page.tmpl")
	if err != nil {
		return nil, err
	}

	layouts, err := filepath.Glob("../web/templates/*.layout.tmpl")
	if err != nil {
		return nil, err
	}

	funcMap := template.FuncMap{
		"slice": func(s string, start, end int) string {
			if start < 0 || start >= len(s) {
				return s
			}
			if end > len(s) {
				end = len(s)
			}
			return s[start:end]
		},
	}

	for _, page := range pages {
		name := filepath.Base(page)
		ts, err := template.New(name).Funcs(funcMap).ParseFiles(page)
		if err != nil {
			return nil, err
		}
		if len(layouts) > 0 {
			ts, err = ts.ParseFiles(layouts...)
			if err != nil {
				return nil, err
			}
		}
		cache[name] = ts
	}
	return cache, nil
}
