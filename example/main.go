// Demo of component-ui: go run ./example, then open http://127.0.0.1:8172
package main

import (
	"bytes"
	_ "embed"
	"html/template"
	"log"
	"net/http"

	componentui "github.com/SORNISITH/component-ui"
	themeui "github.com/SORNISITH/theme-ui"
	"github.com/gin-gonic/gin"
)

//go:embed index.html
var pageText string

var page = template.Must(template.New("page").Funcs(componentui.Funcs()).Parse(pageText))

// check [Private]: stops the demo on a setup error.
func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	r := gin.New()
	check(themeui.New(themeui.Config{Router: r, Pick: func(c *gin.Context) themeui.Theme {
		name, _ := c.Cookie("theme")
		theme, _ := themeui.Find(name)
		return theme
	}}).Init())
	r.GET("/", func(c *gin.Context) {
		if name, set := c.GetQuery("theme"); set {
			if theme, ok := themeui.Find(name); ok {
				c.SetCookie("theme", theme.Name, 0, "/", "", false, true)
			} else {
				c.SetCookie("theme", "", -1, "/", "", false, true)
			}
			c.Redirect(http.StatusSeeOther, "/")
			return
		}
		name, _ := c.Cookie("theme")
		theme, _ := themeui.Find(name)
		var out bytes.Buffer
		err := page.Execute(&out, gin.H{
			"Themes": themeui.Themes,
			"Theme":  theme,
			"Product": componentui.Product{
				Name:       "Green Tea",
				Price:      "$4.50",
				Href:       "#tea",
				Action:     "add",
				ActionText: "Add to cart",
				Value:      "tea-1",
			},
		})
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", out.Bytes())
	})
	check(r.Run("127.0.0.1:8172"))
}
