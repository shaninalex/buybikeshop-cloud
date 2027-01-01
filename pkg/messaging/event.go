package messaging

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"uuid"
)

// Event is the JSON envelope of every message. Type is also the routing key.
type Event struct {
	ID         uuid.UUID       `json:"id"`
	Type       string          `json:"type"`
	Version    int             `json:"version"`
	OccurredAt time.Time       `json:"occurred_at"`
	Producer   string          `json:"producer"`
	Data       json.RawMessage `json:"data"`
}

func NewEvent(producer, eventType string, version int, occurredAt time.Time, data any) (Event, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return Event{}, fmt.Errorf("messaging: marshal %s data: %w", eventType, err)
	}
	e := Event{
		ID:         uuid.NewV7(),
		Type:       eventType,
		Version:    version,
		OccurredAt: occurredAt.UTC(),
		Producer:   producer,
		Data:       raw,
	}
	return e, e.validate()
}

func (e Event) validate() error {
	switch {
	case e.ID == uuid.UUID{}:
		return errors.New("messaging: event id is empty")
	case e.Type == "":
		return errors.New("messaging: event type is empty")
	case e.Version <= 0:
		return errors.New("messaging: event version must be positive")
	}
	return nil
}

func decodeEvent(body []byte) (Event, error) {
	var e Event
	if err := json.Unmarshal(body, &e); err != nil {
		return Event{}, fmt.Errorf("messaging: decode event: %w", err)
	}
	return e, e.validate()
}
