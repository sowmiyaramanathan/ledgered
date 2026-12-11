package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type EventStatus string

const (
	EventStatusReceived  EventStatus = "received"
	EventStatusProcessed EventStatus = "processed"
)

type Event struct {
	ID              uuid.UUID      `gorm:"type:uuid;primaryKey"`
	Source          string         `gorm:"type:varchar(100);not null;uniqueIndex:ux_events_source_external_id,priority:1"`
	ExternalEventID string         `gorm:"type:varchar(255);not null;uniqueIndex:ux_events_source_external_id,priority:2"`
	EventType       string         `gorm:"type:varchar(100);not null"`
	Payload         datatypes.JSON `gorm:"type:jsonb;not null"`
	PayloadHash     string         `gorm:"type:char(64);not null"`
	Status          EventStatus    `gorm:"type:varchar(20);not null"`
	ReceivedAt      time.Time      `gorm:"not null"`
	UpdatedAt       time.Time
}
