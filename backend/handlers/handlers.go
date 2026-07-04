package handlers

import (
	"database/sql"
	"strconv"
	"time"

	"website-monitor/backend/database"

	"github.com/gin-gonic/gin"
)

type CreateHostRequest struct {
	URL           string `json:"url" binding:"required"`
	Name          string `json:"name" binding:"required"`
	CheckInterval int    `json:"check_interval"`
	IsActive      bool   `json:"is_active"`
}

type UpdateHostRequest struct {
	URL           string `json:"url"`
	Name          string `json:"name"`
	CheckInterval int    `json:"check_interval"`
	IsActive      *bool  `json:"is_active"`
}

func GetHosts(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        hosts, err := database.GetHosts(db)
        if err != nil {
            c.JSON(500, gin.H{"error": err.Error()})
            return
        }

        // Если hosts nil, вернем пустой массив
        if hosts == nil {
            hosts = []database.Host{}
        }

        c.JSON(200, hosts)
    }
}

func CreateHost(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateHostRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		host := &database.Host{
			URL:           req.URL,
			Name:          req.Name,
			CheckInterval: req.CheckInterval,
			IsActive:      req.IsActive,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}

		if host.CheckInterval == 0 {
			host.CheckInterval = 300
		}

		if err := database.CreateHost(db, host); err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(201, host)
	}
}

func UpdateHost(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid host ID"})
			return
		}

		host, err := database.GetHost(db, id)
		if err != nil {
			c.JSON(404, gin.H{"error": "Host not found"})
			return
		}

		var req UpdateHostRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		if req.URL != "" {
			host.URL = req.URL
		}
		if req.Name != "" {
			host.Name = req.Name
		}
		if req.CheckInterval > 0 {
			host.CheckInterval = req.CheckInterval
		}
		if req.IsActive != nil {
			host.IsActive = *req.IsActive
		}

		host.UpdatedAt = time.Now()

		if err := database.UpdateHost(db, host); err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, host)
	}
}

func DeleteHost(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid host ID"})
			return
		}

		if err := database.DeleteHost(db, id); err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, gin.H{"message": "Host deleted"})
	}
}

func GetHostStats(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid host ID"})
			return
		}

		host, err := database.GetHost(db, id)
		if err != nil {
			c.JSON(404, gin.H{"error": "Host not found"})
			return
		}

		// Get availability for different periods
		daily, _ := database.GetAvailabilityStats(db, id, 1)
		weekly, _ := database.GetAvailabilityStats(db, id, 7)
		monthly, _ := database.GetAvailabilityStats(db, id, 30)
		yearly, _ := database.GetAvailabilityStats(db, id, 365)

		// Get recent status
		recentStatuses, _ := database.GetRecentStatus(db, id, 50)

		c.JSON(200, gin.H{
			"host": host,
			"stats": gin.H{
				"daily":   daily,
				"weekly":  weekly,
				"monthly": monthly,
				"yearly":  yearly,
			},
			"recent_statuses": recentStatuses,
		})
	}
}

func GetHostIncidents(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        id, err := strconv.ParseInt(c.Param("id"), 10, 64)
        if err != nil {
            c.JSON(400, gin.H{"error": "Invalid host ID"})
            return
        }
        
        // ✅ Получаем все инциденты (активные и закрытые)
        incidents, err := database.GetAllIncidents(db, id, 100)
        if err != nil {
            c.JSON(500, gin.H{"error": err.Error()})
            return
        }
        
        c.JSON(200, incidents)
    }
}

func HealthCheck(c *gin.Context) {
	c.JSON(200, gin.H{"status": "ok", "timestamp": time.Now()})
}
