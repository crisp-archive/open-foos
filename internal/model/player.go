package model

import (
	"gorm.io/gorm"
)

// Player a foosball player
type Player struct {
	gorm.Model

	CreatedBy      uint  `gorm:"created_by;not null" json:"createdBy"`
	OrganizationID uint  `gorm:"organization_id;not null" binding:"required" json:"organizationId"`
	Status         uint8 `gorm:"status;not null" json:"status"`

	Email       string `gorm:"email;unique;not null;" binding:"required,email" json:"email" form:"email"`
	FirstName   string `gorm:"first_name;not null" binding:"required" json:"firstName" form:"firstName"`
	LastName    string `gorm:"last_name;not null" binding:"required" json:"lastName" form:"lastName"`
	NickName    string `gorm:"nick_name;not null" json:"nickName" form:"nickName"`
	Nationality string `gorm:"nationality;not null" json:"nationality" form:"nationality"`
	Location    string `gorm:"location;not null" json:"location"`
	Position    uint8  `gorm:"position;not null" binding:"required,oneof=1 2 3" json:"position" form:"position"`

	Stats []PlayerStat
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
	FirstName      string `binding:"required" json:"firstName"`
	LastName       string `binding:"required" json:"lastName"`
	NickName       string `json:"nickName"`
	Nationality    string `json:"nationality"`
	Location       string `json:"location"`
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
