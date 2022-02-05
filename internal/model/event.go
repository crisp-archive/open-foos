package model

import "gorm.io/gorm"

// Participants types
const (
	Single = iota + 1
	Double
	DrawYourPartner // Single person to join double
)

// Event types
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
	MonsterDYP: {DrawYourPartner},
}

// EventStatus
const (
	EventStatusOK uint8 = iota + 1
	EventStatusDeleted
)

// Event .
type Event struct {
	gorm.Model

	Status         uint8 `gorm:"status;not null" json:"status"`
	Owner          uint  `gorm:"owner;not null;index" json:"owner"`
	CreatedBy      uint  `gorm:"created_by;not null" json:"createdBy"`
	OrganizationID uint  `gorm:"organization_id;not null" json:"organizationId"` // if it's set, the event is on behalf of an organization

	Name         string `gorm:"name;not null" binding:"required,min=2" json:"name"`
	Introduction string `gorm:"introduction;not null" json:"introduction"`
	Location     string `gorm:"location;not null" json:"location"`

	GameMode        uint16 `gorm:"mode;not null" binding:"required" json:"gameMode,string"`
	ParticipantType uint8  `gorm:"participant_type;not null" binding:"required" json:"participantType,string"`
}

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
	Introduction string
	Location     string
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
