package config

import (
    "os"
)

type Config struct {
    DatabasePath   string
    TelegramToken  string
    TelegramChatID string
    DefaultCheckInterval int
}

func LoadConfig() *Config {
    return &Config{
        DatabasePath:   getEnv("DATABASE_PATH", "./monitor.db"),
        TelegramToken:  getEnv("TELEGRAM_TOKEN", ""),
        TelegramChatID: getEnv("TELEGRAM_CHAT_ID", ""),
        DefaultCheckInterval: 300, // 5 minutes in seconds
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}
