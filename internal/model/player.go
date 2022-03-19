package model

import (
	"gorm.io/gorm"
)

// Player a foosball player
type Player struct {
	gorm.Model

	CreatedBy      uint  `gorm:"created_by;not null" json:"createdBy"`
	OrganizationID uint  `binding:"required,gt=1" gorm:"organization_id;not null" json:"organizationId"`
	Status         uint8 `gorm:"status;not null" json:"status"`

	Email       string `binding:"required,email" form:"email" gorm:"email;unique;size:128;not null;" json:"email"`
	FirstName   string `binding:"required,min=1,max=32" form:"firstName" gorm:"first_name;size:32;not null" json:"firstName"`
	LastName    string `binding:"required,min=1,max=32" form:"lastName" gorm:"last_name;size:32;not null" json:"lastName"`
	NickName    string `binding:"max=32" form:"nickName" gorm:"nick_name;size:32;not null" json:"nickName"`
	Nationality string `binding:"max=32" form:"nationality" gorm:"nationality;size:32;not null" json:"nationality"`
	Location    string `binding:"max=256" form:"location" gorm:"location;size:256;not null" json:"location"`
	Position    uint8  `binding:"required,oneof=1 2 3" form:"position" gorm:"position;not null" json:"position"`

	Stats        []PlayerStat
	EventPlayers []EventPlayer
}

// Player positions
const (
	PlayerPositionAll = iota + 1
	PlayerPositionFront
	PlayerPositionBack
)

// Player status
const (
	PlayerStatusOK = iota + 1
	PlayerStatusDeleted
)

// CreatePlayer .
func (m *Model) CreatePlayer(player *Player) error {
	// TODO: check user and organization
	result := m.DB.Create(&player)
	return result.Error
}

// ListPlayerParams .
type ListPlayerParams struct {
	PaginationParams
	OrganizationID uint `form:"organization_id"`
}

// UpdatePlayerParams event fields that available for update
type UpdatePlayerParams struct {
	ID             uint
	UserID         uint
	OrganizationID uint   `binding:"required" json:"organizationID"`
	Email          string `binding:"required" json:"email"`
	FirstName      string `binding:"required,min=1,max=32" json:"firstName"`
	LastName       string `binding:"required,min=1,max=32" json:"lastName"`
	NickName       string `binding:"max=32" json:"nickName"`
	Nationality    string `binding:"max=32" json:"nationality"`
	Location       string `binding:"max=256" json:"location"`
	Position       uint8  `binding:"required,oneof=1 2 3" json:"position"`
}

// UpdatePlayer .
func (m *Model) UpdatePlayer(params UpdatePlayerParams) (*Player, error) {
	// TODO: check player ID
	updatedPlayer := Player{}
	result := m.DB.
		Where("id = ?", params.ID).
		Where("status = ?", OrganizationStatusOK).
		Take(&updatedPlayer)
	if result.Error != nil {
		return nil, result.Error
	}
	if params.Email != updatedPlayer.Email {
		updatedPlayer.Email = params.Email
	}
	if params.FirstName != updatedPlayer.FirstName {
		updatedPlayer.FirstName = params.FirstName
	}
	if params.LastName != updatedPlayer.LastName {
		updatedPlayer.LastName = params.LastName
	}
	if params.NickName != updatedPlayer.NickName {
		updatedPlayer.NickName = params.NickName
	}
	if params.Nationality != updatedPlayer.Nationality {
		updatedPlayer.Nationality = params.Nationality
	}
	if params.Location != updatedPlayer.Location {
		updatedPlayer.Location = params.Location
	}
	if params.Position != updatedPlayer.Position {
		updatedPlayer.Position = params.Position
	}
	err := m.DB.Save(&updatedPlayer).Error
	return &updatedPlayer, err
}

// DeletePlayerParams .
type DeletePlayerParams struct {
	ID     uint
	UserID uint
}

// DeletePlayer .
func (m *Model) DeletePlayer(params DeletePlayerParams) error {
	// TODO: check player ID
	deletedPlayer := Player{}
	err := m.DB.
		Where("id = ?", params.ID).
		Where("status <> ?", PlayerStatusDeleted).
		Take(&deletedPlayer).
		Error
	if err != nil {
		return err
	}
	deletedPlayer.Status = PlayerStatusDeleted
	err = m.DB.Save(&deletedPlayer).Error
	if err != nil {
		return err
	}
	result := m.DB.Delete(&deletedPlayer)
	return result.Error
}

// ListPlayer .
func (m *Model) ListPlayer(params ListPlayerParams) ([]Player, *Pagination, error) {
	var players []Player
	pagination := &Pagination{
		StartFrom: params.StartFrom,
		PageSize:  params.PageSize,
	}
	query := m.DB.
		Model(&Player{}).
		Order("id desc").
		Where("organization_id = ?", params.OrganizationID).
		Where("status = ?", PlayerStatusOK)
	err := query.Count(&pagination.Total).Error
	if err != nil {
		return nil, nil, err
	}

	err = query.
		Where("id > ?", params.StartFrom).
		Limit(params.PageSize).
		Find(&players).
		Error
	if err == nil && len(players) > 0 {
		pagination.NextFrom = players[0].ID
	}
	return players, pagination, err
}

// GetPlayerParams .
type GetPlayerParams struct {
	ID uint
}

// GetPlayer .
func (m *Model) GetPlayer(params GetPlayerParams) (*Player, error) {
	var player Player
	err := m.DB.Where("id = ? AND status <> ?", params.ID, PlayerStatusDeleted).Take(&player).Error
	if err != nil {
		return nil, err
	}
	return &player, err
}
