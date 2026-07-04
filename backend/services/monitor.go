package services

import (
    "database/sql"
    "fmt"
    "log"
    "net/http"
    "runtime/debug"
    "time"
    
    "website-monitor/backend/config"
    "website-monitor/backend/database"
    "website-monitor/backend/telegram"
)

type MonitorService struct {
    db  *sql.DB
    bot *telegram.Bot
    cfg *config.Config
}

func NewMonitorService(db *sql.DB, bot *telegram.Bot, cfg *config.Config) *MonitorService {
    return &MonitorService{
        db:  db,
        bot: bot,
        cfg: cfg,
    }
}

func (s *MonitorService) StartMonitoring() {
    log.Println("🚀 Monitor service started")
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    
    s.checkAllHosts()
    
    for range ticker.C {
        s.checkAllHosts()
    }
}

func (s *MonitorService) checkAllHosts() {
    defer func() {
        if r := recover(); r != nil {
            log.Printf("❌ PANIC in checkAllHosts: %v\n%s", r, debug.Stack())
        }
    }()
    
    hosts, err := database.GetHosts(s.db)
    if err != nil {
        log.Printf("❌ Error getting hosts: %v", err)
        return
    }
    
    for _, host := range hosts {
        if !host.IsActive {
            continue
        }
        
        func() {
            defer func() {
                if r := recover(); r != nil {
                    log.Printf("❌ PANIC in checkHost for host %d: %v", host.ID, r)
                }
            }()
            s.checkHost(host)
        }()
    }
}

func (s *MonitorService) checkHost(host database.Host) {
    start := time.Now()
    
    client := &http.Client{Timeout: 10 * time.Second}
    resp, err := client.Get(host.URL)
    responseTime := time.Since(start).Milliseconds()
    
    status := true
    statusCode := 0
    message := ""
    
    if err != nil {
        status = false
        statusCode = 0
        message = err.Error()
    } else {
        statusCode = resp.StatusCode
        status = statusCode >= 200 && statusCode < 300
        if !status {
            message = fmt.Sprintf("HTTP %d", statusCode)
        }
        resp.Body.Close()
    }
    
    statusRecord := &database.Status{
        HostID:       host.ID,
        Status:       status,
        StatusCode:   statusCode,
        ResponseTime: responseTime,
        Message:      message,
        CheckedAt:    time.Now(),
    }
    
    if err := database.CreateStatus(s.db, statusRecord); err != nil {
        log.Printf("❌ Error creating status for host %d: %v", host.ID, err)
        return
    }
    
    s.handleIncidents(host.ID, status, statusCode, message)
}

func (s *MonitorService) handleIncidents(hostID int64, status bool, statusCode int, message string) {
    activeIncidents, err := database.GetIncidents(s.db, hostID, 1)
    if err != nil {
        log.Printf("❌ Error getting active incidents for host %d: %v", hostID, err)
        return
    }

    hasActiveIncident := len(activeIncidents) > 0

    if status {
        if hasActiveIncident {
            activeIncident := activeIncidents[0]
            duration := int64(time.Since(activeIncident.StartedAt).Seconds())
            if err := database.UpdateIncident(s.db, activeIncident.ID, time.Now(), duration); err != nil {
                log.Printf("❌ Error updating incident for host %d: %v", hostID, err)
                return
            }
            s.sendUpNotification(hostID, duration)
        }
    } else {
        if !hasActiveIncident {
            incident := &database.Incident{
                HostID:     hostID,
                StartedAt:  time.Now(),
                EndedAt:    sql.NullTime{Valid: false},
                StatusCode: statusCode,
                Message:    message,
                Duration:   0,
            }
            if err := database.CreateIncident(s.db, incident); err != nil {
                log.Printf("❌ Error creating incident for host %d: %v", hostID, err)
                return
            }
            s.sendDownNotification(hostID, statusCode, message, 0)
        }
    }
}

func (s *MonitorService) sendDownNotification(hostID int64, statusCode int, message string, responseTime int64) {
    if s.bot == nil {
        return
    }
    
    host, err := database.GetHost(s.db, hostID)
    if err != nil {
        log.Printf("❌ Error getting host %d: %v", hostID, err)
        return
    }
    
    msg := fmt.Sprintf("🚨 *Сайт недоступен!*\n\n*URL:* `%s`\n*Имя:* %s\n*Статус код:* %d\n*Ошибка:* %s\n*Время:* %s",
        host.URL, host.Name, statusCode, message, time.Now().Format("2006-01-02 15:04:05"))
    
    if err := s.bot.SendMessage(msg); err != nil {
        log.Printf("❌ Error sending DOWN notification for host %d: %v", hostID, err)
    }
}

func (s *MonitorService) sendUpNotification(hostID int64, durationSeconds int64) {
    if s.bot == nil {
        return
    }
    
    host, err := database.GetHost(s.db, hostID)
    if err != nil {
        log.Printf("❌ Error getting host %d: %v", hostID, err)
        return
    }
    
    var durationStr string
    if durationSeconds < 60 {
        durationStr = fmt.Sprintf("%d сек", durationSeconds)
    } else if durationSeconds < 3600 {
        durationStr = fmt.Sprintf("%d мин %d сек", durationSeconds/60, durationSeconds%60)
    } else {
        durationStr = fmt.Sprintf("%d ч %d мин", durationSeconds/3600, (durationSeconds%3600)/60)
    }
    
    msg := fmt.Sprintf("✅ *Сайт восстановлен!*\n\n*URL:* `%s`\n*Имя:* %s\n*Длительность сбоя:* %s\n*Время:* %s",
        host.URL, host.Name, durationStr, time.Now().Format("2006-01-02 15:04:05"))
    
    if err := s.bot.SendMessage(msg); err != nil {
        log.Printf("❌ Error sending UP notification for host %d: %v", hostID, err)
    }
}