// scraper/habr.go
package scraper

import (
	"encoding/xml"
	"log"
	"net/http"
	"time"
)

type News struct {
	Title string
	URL   string
	Text  string
}

// RSS-структура Habr (только нужные поля)
type RSS struct {
	Channel struct {
		Items []struct {
			Title string `xml:"title"`
			Link  string `xml:"link"`
		} `xml:"item"`
	} `xml:"channel"`
}

func FetchHabrNews() ([]News, error) {
	var result []News

	client := &http.Client{Timeout: 15 * time.Second}

	// Официальный RSS-фид Go-статей на Хабре — работает всегда
	resp, err := client.Get("https://habr.com/ru/rss/hub/go/?fl=ru")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var rss RSS
	if err := xml.NewDecoder(resp.Body).Decode(&rss); err != nil {
		return nil, err
	}

	count := 0
	for _, item := range rss.Channel.Items {
		if count >= 10 {
			break
		}
		if item.Title == "" || item.Link == "" {
			continue
		}

		result = append(result, News{
			Title: item.Title,
			URL:   item.Link,
			Text:  item.Title,
		})
		count++
	}

	log.Printf("Успешно получили %d новостей через RSS Habr", len(result))
	return result, nil
}