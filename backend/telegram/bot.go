package telegram

import (
    "fmt"
    "io"
    "net/http"
    "net/url"
    "strings"
    "time"
)

type Bot struct {
    token  string
    chatID string
}

func NewBot(token, chatID string) (*Bot, error) {
    if token == "" {
        return nil, fmt.Errorf("Telegram token is required")
    }
    
    token = strings.ReplaceAll(token, `"`, "")
    token = strings.ReplaceAll(token, `'`, "")
    token = strings.TrimSpace(token)

    chatID = strings.ReplaceAll(chatID, `"`, "")
    chatID = strings.ReplaceAll(chatID, `'`, "")
    chatID = strings.TrimSpace(chatID)
    
    return &Bot{
        token:  token,
        chatID: chatID,
    }, nil
}

func (b *Bot) SendMessage(text string) error {
    if b.chatID == "" {
        return nil
    }
    
    text = escapeMarkdown(text)
    
    data := url.Values{}
    data.Set("chat_id", b.chatID)
    data.Set("text", text)
    data.Set("parse_mode", "Markdown")
    
    telegramURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", b.token)
    
    req, err := http.NewRequest("POST", telegramURL, strings.NewReader(data.Encode()))
    if err != nil {
        return err
    }
    
    req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
    req.Header.Set("Content-Length", fmt.Sprintf("%d", len(data.Encode())))
    
    client := &http.Client{Timeout: 10 * time.Second}
    resp, err := client.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    
    body, _ := io.ReadAll(resp.Body)
    
    if resp.StatusCode != http.StatusOK {
        return fmt.Errorf("telegram API error: %d - %s", resp.StatusCode, string(body))
    }
    
    return nil
}

func escapeMarkdown(text string) string {
    text = strings.ReplaceAll(text, "_", "\\_")
    text = strings.ReplaceAll(text, "*", "\\*")
    text = strings.ReplaceAll(text, "[", "\\[")
    text = strings.ReplaceAll(text, "]", "\\]")
    text = strings.ReplaceAll(text, "(", "\\(")
    text = strings.ReplaceAll(text, ")", "\\)")
    return text
}