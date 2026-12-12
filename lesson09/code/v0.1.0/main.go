package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func routes() *gin.Engine {
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})
	return r
}

func main() {
	if err := routes().Run("127.0.0.1:8080"); err != nil {
		log.Fatal(err)
	}
}
