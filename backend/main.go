package main

import (
    "log"
    "os"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
    "website-monitor/backend/config"
    "website-monitor/backend/database"
    "website-monitor/backend/handlers"
    "website-monitor/backend/services"
    "website-monitor/backend/telegram"
)

func main() {
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found, using environment variables")
    }

    cfg := config.LoadConfig()

    db, err := database.InitDB(cfg.DatabasePath)
    if err != nil {
        log.Fatalf("Failed to initialize database: %v", err)
    }
    defer db.Close()

    tgBot, err := telegram.NewBot(cfg.TelegramToken, cfg.TelegramChatID)
    if err != nil {
        log.Printf("Warning: Failed to initialize Telegram bot: %v", err)
        tgBot = nil
    }

    monitorService := services.NewMonitorService(db, tgBot, cfg)

    go monitorService.StartMonitoring()

    r := gin.Default()

    api := r.Group("/api")
    {
        api.GET("/hosts", handlers.GetHosts(db))
        api.POST("/hosts", handlers.CreateHost(db))
        api.PUT("/hosts/:id", handlers.UpdateHost(db))
        api.DELETE("/hosts/:id", handlers.DeleteHost(db))
        api.GET("/hosts/:id/stats", handlers.GetHostStats(db))
        api.GET("/hosts/:id/incidents", handlers.GetHostIncidents(db))
        api.GET("/health", handlers.HealthCheck)
    }

    r.Static("/static", "./frontend")
    r.LoadHTMLGlob("frontend/*.html")
    r.GET("/", func(c *gin.Context) {
        c.File("./frontend/index.html")
    })

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    log.Printf("Server starting on port %s", port)
    if err := r.Run(":" + port); err != nil {
        log.Fatalf("Failed to start server: %v", err)
    }
}