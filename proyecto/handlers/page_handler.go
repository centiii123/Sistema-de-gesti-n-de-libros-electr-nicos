package handlers

import (
	"html/template"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

type PageData struct {
	Title       string
	ModuleHTML  template.HTML
	ModuleCSS   string
	ModuleJS    string
	CurrentPath string
}

func RenderPage(title string, htmlPath string, cssPath string, jsPath string) gin.HandlerFunc {
	return func(c *gin.Context) {
		contenido, err := os.ReadFile(htmlPath)
		if err != nil {
			c.String(http.StatusInternalServerError, "No se pudo cargar la vista: %v", err)
			return
		}

		c.HTML(http.StatusOK, "base.html", PageData{
			Title:       title,
			ModuleHTML:  template.HTML(contenido),
			ModuleCSS:   cssPath,
			ModuleJS:    jsPath,
			CurrentPath: c.Request.URL.Path,
		})
	}
}
