package main

import (
	"io"
	"text/template"
	"user-manager/db"
	"user-manager/handlers"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	db.Init()

	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Template renderer (simple html/template version)
	e.Renderer = &TemplateRenderer{
		templates: template.Must(template.ParseGlob("templates/*.html")),
	}

	// Routes
	e.GET("/", handlers.ShowUsers)
	e.POST("/add", handlers.AddUser)

	// Static files (if you add css/js later)
	// e.Static("/static", "static")

	e.Logger.Fatal(e.Start(":8080"))
}

// Simple renderer using html/template
type TemplateRenderer struct {
	templates *template.Template
}

func (t *TemplateRenderer) Render(w io.Writer, name string, data interface{}, c echo.Context) error {
	return t.templates.ExecuteTemplate(w, name, data)
}
