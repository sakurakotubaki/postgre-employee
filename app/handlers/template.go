package handlers

import (
	"embed"
	"html/template"
	"io"
	"strings"

	"github.com/gofiber/fiber/v2"
)

//go:embed templates/*
var templatesFS embed.FS

type TemplateEngine struct {
	templates *template.Template
}

func NewTemplateEngine() *TemplateEngine {
	tmpl := template.Must(template.ParseFS(templatesFS, "templates/*.html"))
	return &TemplateEngine{templates: tmpl}
}

func (t *TemplateEngine) Render(w io.Writer, name string, data interface{}, layout ...string) error {
	return t.templates.ExecuteTemplate(w, name, data)
}

func (t *TemplateEngine) Load() error {
	return nil
}

// RenderHTML renders a template and returns the result as string
func (h *Handler) RenderHTML(c *fiber.Ctx, name string, data fiber.Map) error {
	var buf strings.Builder
	if err := c.App().Config().Views.Render(&buf, name, data); err != nil {
		return err
	}
	c.Set("Content-Type", "text/html; charset=utf-8")
	return c.SendString(buf.String())
}
