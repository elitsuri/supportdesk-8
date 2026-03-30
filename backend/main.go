package main

import (
    "github.com/gin-gonic/gin"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "log"
    "os"
)

type User struct {
    gorm.Model
    Email          string `gorm:"uniqueIndex;not null"`
    FullName       string
    HashedPassword string `gorm:"not null"`
    IsActive       bool   `gorm:"default:true"`
    Items          []Item
}

type Item struct {
    gorm.Model
    Title       string `gorm:"not null"`
    Description string
    OwnerID     uint
    Owner       User
}

var db *gorm.DB

func main() {
    var err error
    dsn := os.Getenv("DATABASE_URL")
    if dsn == "" {
        dsn = "host=localhost user=appuser password=apppass dbname=app_db port=5432 sslmode=disable"
    }
    db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }

    db.AutoMigrate(&User{}, &Item{})

    r := gin.Default()
    r.Use(corsMiddleware())

    api := r.Group("/api/v1")
    {
        api.GET("/items", getItems)
        api.POST("/items", createItem)
        api.GET("/items/:id", getItem)
        api.DELETE("/items/:id", deleteItem)
    }

    r.Run(":8080")
}

func corsMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
        c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        c.Next()
    }
}

func getItems(c *gin.Context) {
    var items []Item
    db.Find(&items)
    c.JSON(200, items)
}

func createItem(c *gin.Context) {
    var item Item
    if err := c.ShouldBindJSON(&item); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    db.Create(&item)
    c.JSON(201, item)
}

func getItem(c *gin.Context) {
    var item Item
    if err := db.First(&item, c.Param("id")).Error; err != nil {
        c.JSON(404, gin.H{"error": "Item not found"})
        return
    }
    c.JSON(200, item)
}

func deleteItem(c *gin.Context) {
    db.Delete(&Item{}, c.Param("id"))
    c.Status(204)
}
