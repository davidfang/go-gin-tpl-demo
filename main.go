package main

import (
	"html/template"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

func loadTemplates() *template.Template {
	tpl := template.Must(template.New("").ParseGlob("templates/**/*.html"))
	return tpl
}
func Render(
	c *gin.Context,
	layout string, // "frontend" | "admin"
	page string, // "pages/home.html"
	data gin.H,
) {
	if data == nil {
		data = gin.H{}
	}

	files := expandGlob(
		"templates/base.html",
		"templates/partials/*.html",
		"templates/layouts/"+layout+".html",
		"templates/"+page,
	)

	tpl := template.Must(template.ParseFiles(files...))

	c.Status(http.StatusOK)
	c.Header("Content-Type", "text/html; charset=utf-8")

	if err := tpl.ExecuteTemplate(c.Writer, "base", data); err != nil {
		panic(err)
	}
}

func expandGlob(patterns ...string) []string {
	var files []string
	for _, p := range patterns {
		matches, err := filepath.Glob(p)
		if err != nil {
			panic(err)
		}
		files = append(files, matches...)
	}
	return files
}
func Render2(
	c *gin.Context,
	layout string, // frontend / admin
	page string, // pages/xxx.html
	data gin.H,
) {
	if data == nil {
		data = gin.H{}
	}

	// layout 决定 body 模板
	switch layout {
	case "frontend":
		data["__layout"] = "layouts/frontend.html"
	case "admin":
		data["__layout"] = "layouts/admin.html"
	}

	c.HTML(http.StatusOK, "base", data)
}

func main() {
	r := gin.Default()
	r.GET("/home", func(c *gin.Context) {
		Render(c, "frontend", "pages/home.html", gin.H{
			"Title": "首页",
		})
	})

	r.GET("/admin/users", func(c *gin.Context) {
		Render(c, "admin", "pages/admin/users.html", gin.H{
			"Title": "用户管理",
		})
	})

	r.Run(":8080")
}
