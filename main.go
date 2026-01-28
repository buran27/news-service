package main

import (
	"context"
	"log"
	"time"

	_ "github.com/lib/pq"
	"news-service/ai"
	"news-service/db"
	"news-service/grpc"
	"news-service/kafka"
	"news-service/scraper"
	"news-service/web"
)

func main() {
	// Подключаемся к БД
	if err := db.InitDB(); err != nil {
		log.Fatal(err)
	}

	// Запускаем всё в фоне
	go grpc.StartGRPCServer()
	go web.StartWebServer()
	go kafka.ConsumeNotifications()

	// Сразу при старте — пробуем спарсить Habr (чтобы не ждать час)
	go runScraper()

	// Основной цикл — каждые 30 минут (можно потом вернуть на час)
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		runScraper()
	}
}
func runScraper() {
    log.Println("Начинаем сбор новостей с Habr...")

    newsList, err := scraper.FetchHabrNews()
    if err != nil {
        log.Printf("Ошибка скрейпинга: %v", err)
        return
    }
    if len(newsList) == 0 {
        log.Println("Ничего не спарсили")
        return
    }

    log.Printf("Получили %d новостей, начинаем делать выжимки...", len(newsList))

    for _, n := range newsList {
    log.Printf("Обрабатываю новость: %s", n.Title)

    // Проверка на дубликат
    var exists bool
    err := db.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM news WHERE url = $1)", n.URL).Scan(&exists)
    if err != nil {
        log.Printf("Ошибка проверки дубликата: %v", err)
        continue
    }
    if exists {
        log.Printf("Новость уже есть в базе, пропускаем: %s", n.Title)
        continue
    }

    log.Println("Отправляю запрос в DeepSeek...")
    summary, err := ai.Summarize(n.Title)
    if err != nil {
        log.Printf("DeepSeek вернул ошибку: %v", err)
        summary = "Не удалось сделать выжимку"
    } else {
        log.Printf("DeepSeek ответил успешно! Выжимка (%d символов)", len(summary))
    }


    // Сохраняем в базу
    var id int
    err = db.DB.QueryRow(`
        INSERT INTO news (title, url, summary, original_text, created_at)
        VALUES ($1, $2, $3, $4, NOW()) RETURNING id`,
        n.Title, n.URL, summary, n.Title).Scan(&id)

    if err != nil {
        log.Printf("Ошибка вставки в БД: %v", err)
        continue
    }

    log.Printf("Успешно сохранена новость ID=%d: %s", id, n.Title)
    kafka.ProduceNews(context.Background(), id, n.Title)
}
}