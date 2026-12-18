package service

import (
	"time"
	"uuid"
)

type AllowedPayload interface {
	isEventPayload()
}

type Event struct {
	Type      string         `json:"type"`
	FreezerID uuid.UUID      `json:"freezerID"`
	Timestamp time.Time      `json:"timestamp"`
	Payload   AllowedPayload `json:"payload"`
}
type FreezerCreated struct {
	Width  int `json:"width"`
	Depth  int `json:"depth"`
	Height int `json:"height"`
}

func (FreezerCreated) isEventPayload() {}

type OccupantAdded struct {
	OccupantID   uuid.UUID `json:"occupantID"`
	OccupantName string    `json:"occupantName"`
}

func (OccupantAdded) isEventPayload() {}

type ItemRemoved struct {
	ItemID uuid.UUID `json:"itemID"`
}

func (ItemRemoved) isEventPayload() {}

type ItemAdded struct {
	ItemID     uuid.UUID `json:"itemID"`
	Name       string    `json:"name"`
	Width      int       `json:"width"`
	Depth      int       `json:"depth"`
	Height     int       `json:"height"`
	OwnerID    uuid.UUID `json:"ownerID"`
	ExpiryDate time.Time `json:"expiryDate"`
}

func (ItemAdded) isEventPayload() {}
