package main

import (
	"log"
	"net/http"
	"os"

	"github.com/danielopara/wardrobe-api/internal/db"
	"github.com/gin-gonic/gin"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	gdb, err := db.Connect(dbURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		sqlDB, err := gdb.DB()
		if err != nil || sqlDB.PingContext(c.Request.Context()) != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_down"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	log.Println("listening on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
