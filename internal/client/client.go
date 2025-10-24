package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type LocationData struct {
	UserID   string `json:"userId"`
	ZoneName string `json:"zoneName"`
}

type LevelData struct {
	UserID string `json:"userId"`
	Level  int    `json:"level"`
}

type Client struct {
	httpClient   *http.Client
	zoneURL      string
	levelURL     string
	userUUID     string
}

func NewClient(baseURL, userUUID string) *Client {
	// Нормализуем базовый URL
	baseURL = normalizeBaseURL(baseURL)
	
	// Создаем URL для зон и уровней на основе базового URL (только хост)
	zoneURL := baseURL + "/api/zone-update"
	levelURL := baseURL + "/api/level-update"
	
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		zoneURL:  zoneURL,
		levelURL: levelURL,
		userUUID: userUUID,
	}
}

// normalizeBaseURL нормализует базовый URL, убирая лишние пути и слеши
func normalizeBaseURL(baseURL string) string {
	// Убираем пробелы
	baseURL = strings.TrimSpace(baseURL)
	
	// Убираем все trailing slashes (включая множественные)
	baseURL = strings.TrimRight(baseURL, "/")
	
	// Если пользователь скопировал полный URL с API path, убираем его
	if strings.Contains(baseURL, "/api/") {
		// Находим позицию /api/ и обрезаем всё что после неё
		if idx := strings.Index(baseURL, "/api/"); idx != -1 {
			baseURL = baseURL[:idx]
		}
	}
	
	return baseURL
}

func (c *Client) SendLocation(location string, timestamp time.Time) error {
	data := LocationData{
		UserID:   c.userUUID,
		ZoneName: location,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	maxRetries := 3
	var lastErr error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		if err := c.sendRequest(jsonData, c.zoneURL); err != nil {
			lastErr = err
			
			if attempt < maxRetries {
				backoff := time.Duration(attempt) * 2 * time.Second
				fmt.Printf("[HTTP] Zone update failed (attempt %d/%d), retrying in %v\n", attempt, maxRetries, backoff)
				time.Sleep(backoff)
				continue
			}
		} else {
			return nil
		}
	}

	return fmt.Errorf("failed to send after %d attempts: %w", maxRetries, lastErr)
}

func (c *Client) SendLevel(level int) error {
	data := LevelData{
		UserID: c.userUUID,
		Level:  level,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	maxRetries := 3
	var lastErr error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		if err := c.sendRequest(jsonData, c.levelURL); err != nil {
			lastErr = err
			
			if attempt < maxRetries {
				backoff := time.Duration(attempt) * 2 * time.Second
				fmt.Printf("[HTTP] Level update failed (attempt %d/%d), retrying in %v\n", attempt, maxRetries, backoff)
				time.Sleep(backoff)
				continue
			}
		} else {
			return nil
		}
	}

	return fmt.Errorf("failed to send level after %d attempts: %w", maxRetries, lastErr)
}

func (c *Client) sendRequest(jsonData []byte, url string) error {
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "PoE-Leveling-Watcher/1.0.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Читаем тело ответа только при ошибке
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("server error %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

func (c *Client) Close() error {
	c.httpClient.CloseIdleConnections()
	return nil
}