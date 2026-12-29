package main

import (
	"log"
	"net/http"

	"example.com/event-app/models"
	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()

	api := server.Group("/api")
	{
		api.GET("/events", getEvents)
		api.POST("/events", createEvent)
	}

	if err := server.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

func getEvents(c *gin.Context) {
	events := models.GetAll()
	c.JSON(http.StatusOK, events)
}

func createEvent(c *gin.Context) {
	var event models.Event

	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	event.ID = len(models.GetAll()) + 1
	event.UserID = 1

	event.Save()

	c.JSON(http.StatusCreated, event)
}
