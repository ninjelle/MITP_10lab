package main

import (
    "github.com/gin-gonic/gin"
)

func main() {
    r := gin.Default()
    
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