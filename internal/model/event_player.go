package model

import (
	"fmt"

	"gorm.io/gorm"
)

// EventPlayer .
type EventPlayer struct {
	gorm.Model

	EventID  uint `gorm:"event_id" json:"eventId"`
	Event    Event
	PlayerID uint `gorm:"playerId" json:"player_id"`
	Player   Player

	Status uint8 `gorm:"status;not null" json:"status,omitempty"`
}

// EventPlayerStatus
const (
	EventPlayerStatusOK uint8 = iota + 1
	EventPlayerStatusDeleted
	EventPlayerStatusDeactivated
)

// CreateEventPlayer bind a player and an event together as a new relation
func (m *Model) CreateEventPlayer(eplayer *EventPlayer) error {
	if eplayer.EventID <= 0 {
		return fmt.Errorf("Invalid event ID: %d", eplayer.EventID)
	}
	if eplayer.PlayerID <= 0 {
		return fmt.Errorf("Invalid player ID: %d", eplayer.PlayerID)
	}
	event, err := m.GetEvent(GetEventParams{ID: eplayer.EventID})
	if err != nil {
		return err
	}
	if event.Status != EventStatusOK {
		return fmt.Errorf("Invalid event status: %d %d", eplayer.EventID, event.Status)
	}
	player, err := m.GetPlayer(GetPlayerParams{ID: eplayer.PlayerID})
	if err != nil {
		return err
	}
	if player.Status != PlayerStatusOK {
		return fmt.Errorf("Invalid event status: %d %d", eplayer.PlayerID, player.Status)
	}
	eplayer.Status = EventPlayerStatusOK
	result := m.DB.Create(&eplayer)
	return result.Error
}

// DeleteEventPlayerParams .
type DeleteEventPlayerParams struct {
	EventID  uint
	PlayerID uint
}

// DeleteEventPlayer .
func (m *Model) DeleteEventPlayer(params DeleteEventPlayerParams) error {
	deletedEventPlayer := EventPlayer{}
	err := m.DB.
		Where("event_id = ? AND player_id = ?", params.EventID, params.PlayerID).
		Where("status <> ?", EventPlayerStatusDeleted).
		Take(&deletedEventPlayer).
		Error
	if err != nil {
		return err
	}
	deletedEventPlayer.Status = EventPlayerStatusDeleted
	err = m.DB.Save(&deletedEventPlayer).Error
	if err != nil {
		return err
	}
	result := m.DB.Delete(&deletedEventPlayer)
	return result.Error
}

// UpdateEventPlayerParams .
type UpdateEventPlayerParams struct {
	EventID  uint
	PlayerID uint
	Status   uint8
}

// UpdateEventPlayer .
func (m *Model) UpdateEventPlayer(params UpdateEventPlayerParams) (*EventPlayer, error) {
	updatedEventPlayer := EventPlayer{}
	result := m.DB.
		Where("event_id = ? AND player_id = ?", params.EventID, params.PlayerID).
		Where("status <> ?", EventPlayerStatusDeleted).
		Take(&updatedEventPlayer)
	if result.Error != nil {
		return nil, result.Error
	}
	if params.Status == EventPlayerStatusDeactivated || params.Status == EventPlayerStatusOK {
		updatedEventPlayer.Status = params.Status
	}
	err := m.DB.Save(&updatedEventPlayer).Error
	return &updatedEventPlayer, err
}
