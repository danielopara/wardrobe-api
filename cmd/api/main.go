package main

import (
	"log"
	"net/http"
	"os"

	"github.com/danielopara/wardrobe-api/internal/db"
	"github.com/danielopara/wardrobe-api/internal/handlers"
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

	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		log.Fatal("JWT_SECRET must be at least 32 characters")
	}

	h := &handlers.Handler{DB: gdb, JWTSecret: []byte(secret)}

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		sqlDB, err := gdb.DB()
		if err != nil || sqlDB.PingContext(c.Request.Context()) != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_down"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.POST("/auth/register", h.Register)
	r.POST("/auth/login", h.Login)

	authed := r.Group("/", h.RequireAuth())
	authed.GET("/me", h.Me)

	authed.GET("/items", h.ListItems)
	authed.POST("/items", h.CreateItem)
	authed.GET("/items/:id", h.GetItem)
	authed.PUT("/items/:id", h.UpdateItem)
	authed.DELETE("/items/:id", h.DeleteItem)

	log.Println("listening on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
