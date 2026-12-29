package models

import "time"

type Event struct {
	ID          int       `json:"id"`
	Name        string    `json:"name" binding:"required"`
	Description string    `json:"description" binding:"required"`
	Location    string    `json:"location" binding:"required"`
	DateTime    time.Time `json:"dateTime" binding:"required"`
	UserID      int       `json:"userId"`
}

var events []Event = []Event{}

// function untuk menyimpan
func (e Event) Save() {
	events = append(events, e)
}

// function untuk menampilkan
func GetAll() []Event {
	return events
}
