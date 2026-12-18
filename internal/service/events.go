package service

import (
	"time"
	"uuid"
)

type Event struct {
	Type      string    `json:"type"`
	FreezerID uuid.UUID `json:"freezerID"`
	Timestamp time.Time `json:"timestamp"`
	Payload   any       `json:"payload"`
}
type FreezerCreated struct {
	Width  int `json:"width"`
	Depth  int `json:"depth"`
	Height int `json:"height"`
}

type OccupantAdded struct {
	OccupantID   uuid.UUID `json:"occupantID"`
	OccupantName string    `json:"occupantName"`
}

type ItemRemoved struct {
	ItemID uuid.UUID `json:"itemID"`
}

type ItemAdded struct {
	ItemID     uuid.UUID `json:"itemID"`
	Name       string    `json:"name"`
	Width      int       `json:"width"`
	Depth      int       `json:"depth"`
	Height     int       `json:"height"`
	OwnerID    uuid.UUID `json:"ownerID"`
	ExpiryDate time.Time `json:"expiryDate"`
}
