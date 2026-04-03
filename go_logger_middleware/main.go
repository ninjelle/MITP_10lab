package main

import (
	"log"
    "time"
    "github.com/gin-gonic/gin"
)

func LoggerMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        startTime := time.Now()
        
        method := c.Request.Method
        path := c.Request.URL.Path
        clientIP := c.ClientIP()
        userAgent := c.Request.UserAgent()
        
        log.Printf("→ [START] %s %s | IP: %s | UA: %s", 
            method, path, clientIP, userAgent)
        
        c.Next()
        
        endTime := time.Now()
        latency := endTime.Sub(startTime)
        statusCode := c.Writer.Status()
        
        statusColor := getStatusColor(statusCode)
        
        log.Printf("← [END] %s %s | Статус: %s%d\x1b[0m | Время: %v", 
            method, path, statusColor, statusCode, latency)
    }
}

func getStatusColor(statusCode int) string {
    switch {
    case statusCode >= 200 && statusCode < 300:
        return "\x1b[32m"
    case statusCode >= 300 && statusCode < 400:
        return "\x1b[33m"
    case statusCode >= 400 && statusCode < 500:
        return "\x1b[31m"
    default:
        return "\x1b[35m"
    }
}

func main() {
    r := gin.New()

	r.Use(LoggerMiddleware())
    
    r.Use(gin.Recovery())
    
    r.GET("/ping", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "pong"})
    })
    
    r.GET("/users/:id", func(c *gin.Context) {
        id := c.Param("id")
        c.JSON(200, gin.H{"user_id": id, "name": "John"})
    })
    
    r.POST("/users", func(c *gin.Context) {
        c.JSON(201, gin.H{"status": "created"})
    })
    
    r.Run(":8080")
}