// ai/deepseek.go
package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"strings"
)

func Summarize(text string) (string, error) {
	apiKey := "sk-G2vGux8-Uw1gK3d9O6whBg" // твой ключ

	payload := map[string]any{
		"model": "deepseek-chat",
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": "Кратко перескажи новость в 2–3 предложения на русском:\n\n" + text,
			},
		},
		"max_tokens": 300,
	}

	jsonBody, _ := json.Marshal(payload)

	req, err := http.NewRequest("POST", "https://api.artemox.com/v1/chat/completions", bytes.NewBuffer(jsonBody))
	if err != nil{
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	// Включаем полный дамп запроса и ответа
	dump, _ := httputil.DumpRequestOut(req, true)
	log.Printf("Запрос к DeepSeek:\n%s\n", string(dump))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	log.Printf("DeepSeek ответ (статус %d):\n%s\n", resp.StatusCode, string(bodyBytes))

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("DeepSeek вернул %d", resp.StatusCode)
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return "", err
	}

	if result.Error.Message != "" {
		return "", fmt.Errorf("DeepSeek ошибка: %s", result.Error.Message)
	}

	if len(result.Choices) == 0 {
		return "Пустой ответ от DeepSeek", nil
	}

	content := strings.TrimSpace(result.Choices[0].Message.Content)
	if content == "" {
		return "DeepSeek вернул пустой content", nil
	}

	return content, nil
}