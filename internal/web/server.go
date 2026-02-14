// Package web provides web server utilities and template rendering
package web

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Server represents a web server
type Server struct {
	Engine    *gin.Engine
	Templates *template.Template
	Port      int
}

// NewServer creates a new web server
func NewServer(port int, debug bool) *Server {
	if !debug {
		gin.SetMode(gin.ReleaseMode)
	}
	
	return &Server{
		Engine: gin.Default(),
		Port:   port,
	}
}

// LoadTemplates loads HTML templates from embedded filesystem
func (s *Server) LoadTemplates(templatesFS embed.FS, pattern string) error {
	tmpl := template.New("")
	
	err := fs.WalkDir(templatesFS, "templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if matched, _ := fs.Glob(templatesFS, pattern); len(matched) > 0 {
			data, err := templatesFS.ReadFile(path)
			if err != nil {
				return err
			}
			tmpl = template.Must(tmpl.New(path).Parse(string(data)))
		}
		return nil
	})
	
	if err != nil {
		return err
	}
	
	s.Templates = tmpl
	s.Engine.SetHTMLTemplate(tmpl)
	return nil
}

// Run starts the web server
func (s *Server) Run() error {
	return s.Engine.Run(fmt.Sprintf(":%d", s.Port))
}

// Static serves static files from embedded filesystem
func (s *Server) Static(relativePath string, fs embed.FS, root string) {
	s.Engine.StaticFS(relativePath, http.FS(fs))
}
