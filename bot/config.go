package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// Config — конфигурация бота (config.json).
type Config struct {
	WsURL            string `json:"ws_url"`
	Token            string `json:"token"`
	DeepSeekAPIKey   string `json:"deepseek_api_key"`
	DeepSeekBaseURL  string `json:"deepseek_base_url"`
	Model            string `json:"model"`
	SystemPrompt     string `json:"system_prompt"`
	MemoryMessages   int    `json:"memory_messages"`
	RequestTimeoutSec int   `json:"request_timeout_sec"`
	WebSearchEnabled bool `json:"web_search_enabled"`
}

func LoadConfig(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	// Дефолты.
	if c.WsURL == "" {
		c.WsURL = "ws://127.0.0.1:8080/ws"
	}
	if c.DeepSeekBaseURL == "" {
		c.DeepSeekBaseURL = "https://api.deepseek.com"
	}
	if c.Model == "" {
		c.Model = "deepseek-flash"
	}
	if c.SystemPrompt == "" {
		c.SystemPrompt = "Ты — DeepSeek, AI-ассистент в мессенджере. Отвечай кратко, по-русски."
	}
	if c.MemoryMessages <= 0 {
		c.MemoryMessages = 32
	}
	if c.RequestTimeoutSec <= 0 {
		c.RequestTimeoutSec = 10
	}

	// Валидация.
	if c.Token == "" {
		return nil, errors.New("config: token is required")
	}
	if c.DeepSeekAPIKey == "" || c.DeepSeekAPIKey == "sk-REPLACE_ME" {
		return nil, errors.New("config: deepseek_api_key is required (set sk-... in config.json)")
	}

	return &c, nil
}
