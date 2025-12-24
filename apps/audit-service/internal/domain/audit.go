package domain

import (
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	ID         uuid.UUID
	EventType  string
	SKU        string
	Payload    []byte
	OccurredAt time.Time
}

func NewAuditLog(
	eventType string,
	sku string,
	payload []byte,
	occurredAt time.Time,
) AuditLog {
	return AuditLog{
		ID:         uuid.New(),
		EventType:  eventType,
		SKU:        sku,
		Payload:    payload,
		OccurredAt: occurredAt,
	}
}
