package model

import (
	"gorm.io/gorm"
)

// Participants types
const (
	Single = iota + 1
	Double
	DrawYourPartner // Single person to join double
)

// Event Modes
const (
	SwissSystem uint16 = iota + 1
	RoundRobin
	Rounds
	MonsterDYP
	Elimination
	DoubleElimination
	LastManStanding
)

// EventParticipants pairs
var EventParticipants = map[uint16][]uint8{
	MonsterDYP: {Single},
}

// EventStatus
const (
	EventStatusOK uint8 = iota + 1
	EventStatusDeleted
	EventStatusFinished
)

// Event .
type Event struct {
	gorm.Model

	Status         uint8 `gorm:"status;not null" json:"status"`
	Owner          uint  `gorm:"owner;not null;index" json:"owner"`
	CreatedBy      uint  `gorm:"created_by;not null" json:"createdBy"`
	OrganizationID uint  `gorm:"organization_id;not null;index" json:"organizationId"` // if it's set, the event is on behalf of an organization

	Name         string `binding:"required,min=2,max=128" gorm:"name;size:128;not null" json:"name"`
	Introduction string `binding:"max=128" gorm:"introduction;size:128;not null" json:"introduction"`
	Location     string `binding:"max=256" gorm:"location;size:256;not null" json:"location"`

	GameMode        uint16 `binding:"required,oneof=4" gorm:"game_mode;not null" json:"gameMode"`
	GameType        uint8  `binding:"required,oneof=1 2" gorm:"game_type;not null" json:"gameType"`
	ParticipantType uint8  `binding:"required,oneof=1 2 3" gorm:"participant_type;not null" json:"participantType"`

	NumOfTable   uint16 `binding:"required,min=1,max=128" gorm:"num_of_table" json:"numOfTable"`
	NumOfSets    uint16 `binding:"required,oneof=1 3 5 7 9 11 13 15" gorm:"num_of_sets" json:"numOfSets"` // odd number only
	GoalsToWin   uint16 `binding:"required,min=1,max=10" gorm:"goals_to_win" json:"goalsToWin"`
	PointForWin  uint16 `binding:"required" gorm:"point_for_win" json:"pointForWin"`
	PointForDraw uint16 `gorm:"point_for_draw" json:"pointForDraw"` // if it is set to zero, it means no point for draw

	ModeSpecificSettings string `binding:"-" gorm:"mode_specific_settings;type:text" json:"modeSpecificSettings"`

	EventPlayers []EventPlayer `json:"eventPlayers"`
	Rounds       []Round       `json:"rounds"`
	Data         []EventData   `json:"data"`
}

// Event Game Types
const (
	EventGameTypePublic = iota + 1
	EventGameTypePrivate
)

// CreateEvent .
func (m *Model) CreateEvent(event *Event) error {
	// TODO: check organization and user
	if event.OrganizationID > 0 {
	}
	result := m.DB.Create(&event)
	return result.Error
}

// IsValid checks whether game mode and participant type is paired
func (e Event) IsValid() bool {
	if pts, ok := EventParticipants[e.GameMode]; ok {
		for _, pt := range pts {
			if pt == e.ParticipantType {
				return true
			}
		}
	}

	return false
}

// UpdateEventParams event fields that available for update
type UpdateEventParams struct {
	ID           uint
	UserID       uint
	Name         string `binding:"required,min=2"`
	Introduction string `binding:"max=128"`
	Location     string `binding:"max=256"`
}

// UpdateEvent .
func (m *Model) UpdateEvent(params UpdateEventParams) (*Event, error) {
	updatedEvent := Event{}
	result := m.DB.
		Where("id = ?", params.ID).
		Where("owner = ?", params.UserID).
		Where("status = ?", OrganizationStatusOK).
		Take(&updatedEvent)
	if result.Error != nil {
		return nil, result.Error
	}
	if params.Name != updatedEvent.Name {
		updatedEvent.Name = params.Name
	}
	if params.Introduction != updatedEvent.Introduction {
		updatedEvent.Introduction = params.Introduction
	}
	if params.Location != updatedEvent.Location {
		updatedEvent.Location = params.Location
	}
	err := m.DB.Save(&updatedEvent).Error
	return &updatedEvent, err
}

// DeleteEventParams .
type DeleteEventParams struct {
	ID     uint
	UserID uint
}

// DeleteEvent .
func (m *Model) DeleteEvent(params DeleteEventParams) error {
	deletedEvent := Event{}
	err := m.DB.
		Where("id = ?", params.ID).
		Where("owner = ?", params.UserID).
		Where("status <> ?", EventStatusDeleted).
		Take(&deletedEvent).
		Error
	if err != nil {
		return err
	}
	deletedEvent.Status = EventStatusDeleted
	err = m.DB.Save(&deletedEvent).Error
	if err != nil {
		return err
	}
	result := m.DB.Delete(&deletedEvent)
	return result.Error
}

// ListEventParams .
type ListEventParams struct {
	PaginationParams
	UserID uint `binding:"-"`
}

// ListEvent .
func (m *Model) ListEvent(params ListEventParams) ([]Event, *Pagination, error) {
	var events []Event
	pagination := &Pagination{
		StartFrom: params.StartFrom,
		PageSize:  params.PageSize,
	}
	query := m.DB.
		Model(&Event{}).
		Order("id desc").
		Where("owner = ?", params.UserID).
		Where("status = ?", EventStatusOK)
	err := query.Count(&pagination.Total).Error
	if err != nil {
		return nil, nil, err
	}

	err = query.
		Where("id > ?", params.StartFrom).
		Limit(params.PageSize).
		Find(&events).
		Error
	if err == nil && len(events) > 0 {
		pagination.NextFrom = events[0].ID
	}
	return events, pagination, err
}

// FinishEventParams .
type FinishEventParams struct {
	ID     uint
	UserID uint
}

// FinishEvent .
func (m *Model) FinishEvent(params FinishEventParams) error {
	FinishedEvent := Event{}
	err := m.DB.
		Where("id = ?", params.ID).
		Where("owner = ?", params.UserID).
		Where("status = ?", EventStatusOK).
		Take(&FinishedEvent).
		Error
	if err != nil {
		return err
	}
	FinishedEvent.Status = EventStatusFinished
	err = m.DB.Save(&FinishedEvent).Error
	return err
}

// GetEventParams .
type GetEventParams struct {
	ID uint
}

// GetEvent .
func (m *Model) GetEvent(params GetEventParams) (*Event, error) {
	var event Event
	err := m.DB.
		Preload("EventPlayers", m.DB.Where("status <> ?", EventPlayerStatusDeleted)).
		Preload("Rounds", m.DB.Where("status <> ?", RoundStatusDeleted)).
		Preload("Data").
		Where("id = ? AND status <> ?", params.ID, EventStatusDeleted).Take(&event).Error
	if err != nil {
		return nil, err
	}
	return &event, err
}
