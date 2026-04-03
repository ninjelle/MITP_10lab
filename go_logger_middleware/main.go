package main

import (
	"log"
    "time"
    "github.com/gin-gonic/gin"
)

type LogEntry struct {
    Method     string
    Path       string
    ClientIP   string
    UserAgent  string
    StatusCode int
    Latency    time.Duration
}

func GetStatusColor(statusCode int) string {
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

func FormatStartLog(method, path, clientIP, userAgent string) string {
    return logStartLine(method, path, clientIP, userAgent)
}

func FormatEndLog(method, path string, statusCode int, latency time.Duration) string {
    color := GetStatusColor(statusCode)
    return formatEndLogLine(method, path, statusCode, latency, color)
}

func logStartLine(method, path, clientIP, userAgent string) string {
    // Возвращаем строку, а не вызываем log.Printf
    return "→ [START] " + method + " " + path + " | IP: " + clientIP + " | UA: " + userAgent
}

func formatEndLogLine(method, path string, statusCode int, latency time.Duration, color string) string {
    return "← [END] " + method + " " + path + " | Статус: " + color + itoa(statusCode) + "\x1b[0m | Время: " + latency.String()
}

func itoa(n int) string {
    return string(rune(n + '0'))
}

func formatEndLogSimple(method, path string, statusCode int, latency time.Duration, color string) string {
    return "← [END] " + method + " " + path + " | Статус: " + color + string(rune(statusCode)) + "\x1b[0m | Время: " + latency.String()
}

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
        
        latency := time.Since(startTime)
        statusCode := c.Writer.Status()
        
        log.Printf("← [END] %s %s | Статус: %s%d\x1b[0m | Время: %v", 
            method, path, GetStatusColor(statusCode), statusCode, latency)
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