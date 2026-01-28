// web/web.go
package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"news-service/db"
)

func StartWebServer() {
	r := gin.Default()

	// Загружаем HTML-шаблон (создадим его через секунду)
	r.LoadHTMLFiles("templates/index.html")

	// Главная страница — красивый список новостей
	r.GET("/", func(c *gin.Context) {
		var news []struct {
			Title   string
			Summary string
			URL     string
		}

		rows, err := db.DB.Query(`
			SELECT title, summary, url 
			FROM news 
			ORDER BY created_at DESC 
			LIMIT 20
		`)
		if err != nil {
			c.String(500, "Ошибка БД: %v", err)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var n struct {
				Title   string
				Summary string
				URL     string
			}
			rows.Scan(&n.Title, &n.Summary, &n.URL)
			news = append(news, n)
		}

		c.HTML(http.StatusOK, "index.html", gin.H{
			"news": news,
		})
	})

	// Страница подписки (простая форма)
	r.POST("/subscribe", func(c *gin.Context) {
		email := c.PostForm("email")
		if email == "" {
			c.String(400, "Email пустой")
			return
		}
		_, err := db.DB.Exec("INSERT INTO subscribers (email) VALUES ($1) ON CONFLICT DO NOTHING", email)
		if err != nil {
			c.String(500, "Ошибка сохранения: %v", err)
			return
		}
		c.String(200, "Спасибо! Вы подписаны на уведомления: %s", email)
	})

	r.Run(":8080")
}