package main

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    "github.com/gin-gonic/gin"
)

func setupRouter() *gin.Engine {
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
    
    return r
}

func TestPingEndpoint(t *testing.T) {
    router := setupRouter()
    
    req, _ := http.NewRequest("GET", "/ping", nil)
    
    resp := httptest.NewRecorder()
    
    router.ServeHTTP(resp, req)
    
    if resp.Code != http.StatusOK {
        t.Errorf("Ожидался статус 200, получен %d", resp.Code)
    }
    
    var response map[string]interface{}
    json.Unmarshal(resp.Body.Bytes(), &response)
    
    if response["message"] != "pong" {
        t.Errorf("Ожидалось 'pong', получено '%v'", response["message"])
    }
}

func TestGetUserEndpoint(t *testing.T) {
    router := setupRouter()
    
    req, _ := http.NewRequest("GET", "/users/123", nil)
    resp := httptest.NewRecorder()
    router.ServeHTTP(resp, req)
    
    if resp.Code != http.StatusOK {
        t.Errorf("Ожидался статус 200, получен %d", resp.Code)
    }
    
    var response map[string]interface{}
    json.Unmarshal(resp.Body.Bytes(), &response)
    
    if response["user_id"] != "123" {
        t.Errorf("Ожидался user_id '123', получен '%v'", response["user_id"])
    }
    
    if response["name"] != "John" {
        t.Errorf("Ожидалось имя 'John', получено '%v'", response["name"])
    }
}

func TestCreateUserEndpoint(t *testing.T) {
    router := setupRouter()
    
    requestBody := map[string]interface{}{
        "name":  "Alice",
        "email": "alice@example.com",
        "age":   25,
    }
    jsonBody, _ := json.Marshal(requestBody)
    
    req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(jsonBody))
    req.Header.Set("Content-Type", "application/json")
    
    resp := httptest.NewRecorder()
    router.ServeHTTP(resp, req)
    
    if resp.Code != http.StatusCreated {
        t.Errorf("Ожидался статус 201, получен %d", resp.Code)
    }
    
    var response map[string]interface{}
    json.Unmarshal(resp.Body.Bytes(), &response)
    
    if response["status"] != "created" {
        t.Errorf("Ожидался статус 'created', получен '%v'", response["status"])
    }
}

func TestNotFoundEndpoint(t *testing.T) {
    router := setupRouter()
    
    req, _ := http.NewRequest("GET", "/nonexistent", nil)
    resp := httptest.NewRecorder()
    router.ServeHTTP(resp, req)
    
    if resp.Code != http.StatusNotFound {
        t.Errorf("Ожидался статус 404, получен %d", resp.Code)
    }
}

func TestMiddlewareDoesNotBreakRequests(t *testing.T) {
    router := setupRouter()
    
    endpoints := []string{"/ping", "/users/1", "/users/2"}
    
    for _, endpoint := range endpoints {
        req, _ := http.NewRequest("GET", endpoint, nil)
        resp := httptest.NewRecorder()
        router.ServeHTTP(resp, req)
        
        if resp.Code != http.StatusOK {
            t.Errorf("Для %s ожидался 200, получен %d", endpoint, resp.Code)
        }
    }
}

func TestMiddlewareWithEmptyRequest(t *testing.T) {
    router := setupRouter()
    
    req, _ := http.NewRequest("POST", "/users", nil)
    resp := httptest.NewRecorder()
    
    router.ServeHTTP(resp, req)
    
    if resp.Code != http.StatusCreated {
        t.Errorf("Ожидался 201, получен %d", resp.Code)
    }
}

func TestDifferentHTTPMethods(t *testing.T) {
    router := setupRouter()
    
    tests := []struct {
        name     string
        method   string
        path     string
        expected int
    }{
        {"GET ping", "GET", "/ping", 200},
        {"GET user", "GET", "/users/5", 200},
        {"POST user", "POST", "/users", 201},
        {"PUT not implemented", "PUT", "/users/1", 404},
        {"DELETE not implemented", "DELETE", "/users/1", 404},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            req, _ := http.NewRequest(tt.method, tt.path, nil)
            resp := httptest.NewRecorder()
            router.ServeHTTP(resp, req)
            
            if resp.Code != tt.expected {
                t.Errorf("%s: ожидался %d, получен %d", tt.name, tt.expected, resp.Code)
            }
        })
    }
}