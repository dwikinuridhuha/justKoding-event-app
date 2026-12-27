package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	var server = gin.Default()

	server.GET("/events", getEvents)
	server.GET("/test", getEvents)

	server.Run(":8080")
}

func getEvents(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Hello World dari event",
	})
}

func getTest(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Ini adalah test",
	})
}
