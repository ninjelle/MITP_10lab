package main

import (
    "testing"
    "time"
)

func TestGetStatusColor(t *testing.T) {
    tests := []struct {
        name       string
        statusCode int
        want       string
    }{
        {"200 OK - зеленый", 200, "\x1b[32m"},
        {"201 Created - зеленый", 201, "\x1b[32m"},
        {"204 No Content - зеленый", 204, "\x1b[32m"},
        {"301 Moved - желтый", 301, "\x1b[33m"},
        {"302 Found - желтый", 302, "\x1b[33m"},
        {"400 Bad Request - красный", 400, "\x1b[31m"},
        {"401 Unauthorized - красный", 401, "\x1b[31m"},
        {"403 Forbidden - красный", 403, "\x1b[31m"},
        {"404 Not Found - красный", 404, "\x1b[31m"},
        {"500 Internal Error - фиолетовый", 500, "\x1b[35m"},
        {"502 Bad Gateway - фиолетовый", 502, "\x1b[35m"},
        {"503 Service Error - фиолетовый", 503, "\x1b[35m"},
        {"999 Unknown - фиолетовый", 999, "\x1b[35m"},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := GetStatusColor(tt.statusCode)
            if got != tt.want {
                t.Errorf("GetStatusColor(%d) = %q, ожидался %q", 
                    tt.statusCode, got, tt.want)
            }
        })
    }
}

func TestLogEntryStructure(t *testing.T) {
    entry := LogEntry{
        Method:     "GET",
        Path:       "/api/users",
        ClientIP:   "192.168.1.1",
        UserAgent:  "curl/7.68.0",
        StatusCode: 200,
        Latency:    150 * time.Microsecond,
    }
    
    if entry.Method != "GET" {
        t.Errorf("Метод = %q, ожидался GET", entry.Method)
    }
    if entry.Path != "/api/users" {
        t.Errorf("Путь = %q, ожидался /api/users", entry.Path)
    }
    if entry.ClientIP != "192.168.1.1" {
        t.Errorf("IP = %q, ожидался 192.168.1.1", entry.ClientIP)
    }
    if entry.UserAgent != "curl/7.68.0" {
        t.Errorf("UserAgent = %q, ожидался curl/7.68.0", entry.UserAgent)
    }
    if entry.StatusCode != 200 {
        t.Errorf("Статус = %d, ожидался 200", entry.StatusCode)
    }
    if entry.Latency != 150*time.Microsecond {
        t.Errorf("Latency = %v, ожидалась 150µs", entry.Latency)
    }
}


func TestLogEntryDifferentValues(t *testing.T) {
    testCases := []struct {
        name      string
        entry     LogEntry
        wantError bool
    }{
        {
            name: "GET запрос",
            entry: LogEntry{
                Method:     "GET",
                Path:       "/",
                ClientIP:   "127.0.0.1",
                UserAgent:  "test",
                StatusCode: 200,
                Latency:    1 * time.Millisecond,
            },
            wantError: false,
        },
        {
            name: "POST запрос с ошибкой",
            entry: LogEntry{
                Method:     "POST",
                Path:       "/users",
                ClientIP:   "10.0.0.1",
                UserAgent:  "curl",
                StatusCode: 400,
                Latency:    500 * time.Microsecond,
            },
            wantError: false,
        },
        {
            name: "DELETE запрос",
            entry: LogEntry{
                Method:     "DELETE",
                Path:       "/users/1",
                ClientIP:   "192.168.1.100",
                UserAgent:  "Mozilla/5.0",
                StatusCode: 204,
                Latency:    300 * time.Microsecond,
            },
            wantError: false,
        },
    }
    
    for _, tc := range testCases {
        t.Run(tc.name, func(t *testing.T) {
            if tc.entry.Method == "" {
                t.Error("Method не должен быть пустым")
            }
            if tc.entry.Path == "" {
                t.Error("Path не должен быть пустым")
            }
            if tc.entry.StatusCode < 100 || tc.entry.StatusCode > 599 {
                t.Errorf("Некорректный статус код: %d", tc.entry.StatusCode)
            }
            if tc.entry.Latency < 0 {
                t.Errorf("Latency не может быть отрицательной: %v", tc.entry.Latency)
            }
        })
    }
}

func TestGetStatusColorBoundaries(t *testing.T) {
    boundaries := []struct {
        statusCode int
        wantColor  string
    }{
        {199, "\x1b[35m"},
        {200, "\x1b[32m"},
        {299, "\x1b[32m"},
        {300, "\x1b[33m"},
        
        {399, "\x1b[33m"},
        {400, "\x1b[31m"},
        
        {499, "\x1b[31m"},
        {500, "\x1b[35m"},
    }
    
    for _, b := range boundaries {
        got := GetStatusColor(b.statusCode)
        if got != b.wantColor {
            t.Errorf("GetStatusColor(%d) = %q, ожидался %q", 
                b.statusCode, got, b.wantColor)
        }
    }
}

func BenchmarkGetStatusColor(b *testing.B) {
    for i := 0; i < b.N; i++ {
        GetStatusColor(200)
        GetStatusColor(404)
        GetStatusColor(500)
    }
}

func BenchmarkLogEntryCreation(b *testing.B) {
    for i := 0; i < b.N; i++ {
        _ = LogEntry{
            Method:     "GET",
            Path:       "/ping",
            ClientIP:   "127.0.0.1",
            UserAgent:  "test",
            StatusCode: 200,
            Latency:    100 * time.Microsecond,
        }
    }
}