package kafka


import (
	"context"
	"fmt"
	"github.com/segmentio/kafka-go"  // Библиотека для Kafka на Go
)

const (
	topic     = "new_news"  // Имя топика для новых новостей
	broker    = "localhost:9092"  // Адрес Kafka
)

// Producer отправляет сообщения в Kafka
func ProduceNews(ctx context.Context, newsID int, title string) error {
	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers: []string{broker},  // Список брокеров
		Topic:   topic,             // Топик
	})
	defer writer.Close()  // Закрываем writer после использования

	// Сообщение: ключ — для партиционирования, value — данные
	msg := kafka.Message{
		Key:   []byte(fmt.Sprintf("news_%d", newsID)),  // Ключ, например "news_1"
		Value: []byte(fmt.Sprintf(`{"id": %d, "title": "%s"}`, newsID, title)),  // JSON-подобное сообщение
	}
	err := writer.WriteMessages(ctx, msg)  // Отправляем
	if err != nil {
		return fmt.Errorf("ошибка отправки в Kafka: %v", err)
	}
	fmt.Printf("Отправлено в Kafka: %s\n", title)
	return nil
}

// Consumer читает из Kafka и "отправляет" уведомления (пока просто print)
func ConsumeNotifications() {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{broker},
		Topic:   topic,
		GroupID: "notification-group",  // Группа консьюмеров для баланса нагрузки
	})
	defer reader.Close()

	for {
		msg, err := reader.ReadMessage(context.Background())  // Читаем сообщение
		if err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			continue
		}
		// Здесь отправь уведомление подписчикам (запроси из DB emails и отправь email)
		fmt.Printf("Получено уведомление: %s (value: %s)\n", msg.Key, msg.Value)
		// TODO: Реальная отправка email
	}
}