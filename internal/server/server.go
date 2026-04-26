package server

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

// Server holds the dependencies for the HTTP server.
type Server struct {
	router    *http.ServeMux
	templates map[string]*template.Template
}

// New creates and returns a new Server instance.
func New() *Server {
	s := &Server{
		router:    http.NewServeMux(),
		templates: make(map[string]*template.Template),
	}
	s.routes()
	// Pre-parse templates on startup
	if err := s.loadTemplates(); err != nil {
		log.Fatalf("could not load templates: %v", err)
	}
	return s
}

// ServeHTTP implements the http.Handler interface.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.router.HandleFunc("/", s.handleHome())
	// Add static file server for CSS, JS, images etc.
	// Assumes static files are in web/static
	staticDir := "./web/static/"
	fs := http.FileServer(http.Dir(staticDir))
	s.router.Handle("/static/", http.StripPrefix("/static/", fs))

	log.Printf("Serving static files from %s", staticDir)
}

func (s *Server) handleHome() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			s.handleNotFound()(w, r)
			return
		}
		s.renderTemplate(w, "home.html", nil)
	}
}

func (s *Server) handleNotFound() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		s.renderTemplate(w, "404.html", nil) // Assuming you'll have a 404.html template
	}
}

// loadTemplates parses all templates from the web/template directory.
func (s *Server) loadTemplates() error {
	// Layouts must be parsed first, or at least with all pages that use them.
	layouts, err := filepath.Glob("web/template/layouts/*.html")
	if err != nil {
		return err
	}

	pages, err := filepath.Glob("web/template/pages/*.html")
	if err != nil {
		return err
	}

	for _, page := range pages {
		// Create a new template set for each page to include the base layout.
		ts, err := template.New(filepath.Base(page)).ParseFiles(append(layouts, page)...)
		if err != nil {
			return err
		}
		s.templates[filepath.Base(page)] = ts
		log.Printf("Loaded template: %s", filepath.Base(page))
	}
	return nil
}

// renderTemplate executes the named template with the given data.
func (s *Server) renderTemplate(w http.ResponseWriter, name string, data interface{}) {
	ts, ok := s.templates[name]
	if !ok {
		http.Error(w, "Could not find template: "+name, http.StatusInternalServerError)
		log.Printf("Template %s not found", name)
		return
	}

	// Execute the template associated with the page name.
	// The base layout is already part of this template set.
	err := ts.ExecuteTemplate(w, "base.html", data) // Assuming "base.html" is your main layout file name
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Printf("Error executing template %s: %v", name, err)
	}
}
