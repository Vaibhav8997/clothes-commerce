package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vaibhav8997/clothes-commerce/services/api/internal/config"
	"github.com/vaibhav8997/clothes-commerce/services/api/internal/db"
)

func main() {
	// load config
	cfg := config.LoadConfig()

	// CONNECT DB
	database := db.Connect(cfg)
	defer database.Close()

	// create router
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	log.Println("Starting server on :8080")
	err := r.Run(":8080")
	if err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
