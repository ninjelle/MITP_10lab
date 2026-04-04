package main

import (
	"log"
    "time"
    "github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"

	_ "ab_fastapi_gin/docs"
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

// PingHandler godoc
// @Summary      Проверка доступности
// @Description  Возвращает pong если сервер работает
// @Tags         Health
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       /ping [get]
func PingHandler(c *gin.Context) {
    c.JSON(200, gin.H{"message": "pong"})
}

// GetUserHandler godoc
// @Summary      Получить пользователя
// @Description  Возвращает пользователя по ID
// @Tags         Users
// @Produce      json
// @Param        id   path      int  true  "ID пользователя"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {string}  string  "Неверный ID"
// @Router       /users/{id} [get]
func GetUserHandler(c *gin.Context) {
    id := c.Param("id")
    c.JSON(200, gin.H{"user_id": id, "name": "John"})
}

// CreateUserHandler godoc
// @Summary      Создать пользователя
// @Description  Создает нового пользователя
// @Tags         Users
// @Accept       json
// @Produce      json
// @Success      201  {object}  map[string]string
// @Router       /users [post]
func CreateUserHandler(c *gin.Context) {
    c.JSON(201, gin.H{"status": "created"})
}

// @title           Go/Gin API
// @version         1.0
// @description     API для сравнения производительности с FastAPI
// @termsOfService  http://swagger.io/terms/

// @contact.name    Твое имя
// @contact.email   your@email.com

// @host            localhost:8080
// @BasePath        /

// @schemes         http
func main() {
    r := gin.New()

	r.Use(LoggerMiddleware())
    r.Use(gin.Recovery())

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
    
    r.GET("/ping", PingHandler)
    r.GET("/users/:id", GetUserHandler)
    r.POST("/users", CreateUserHandler)
    
    r.Run(":8080")
}