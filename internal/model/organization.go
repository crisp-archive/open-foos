package model

import (
	"gorm.io/gorm"
)

// Organization a foosball organization
type Organization struct {
	gorm.Model

	Status       uint8  `gorm:"status;not null" json:"status"`
	Owner        uint   `gorm:"owner;not null;index" json:"owner"`
	CreatedBy    uint   `gorm:"created_by;not null" json:"createdBy"`
	Name         string `binding:"required,min=2,max=128" gorm:"name;size:128;not null" json:"name"`
	Introduction string `binding:"max=128" gorm:"introduction;size:128;not null" json:"introduction"`
	Location     string `binding:"max=256" gorm:"location;size:256;not null" json:"location"`
	Language     string `binding:"max=32" gorm:"language;size:256;not null" json:"language"`

	Players []Player
}

// Organization Status
const (
	OrganizationStatusOK = iota + 1
	OrganizationStatusDeleted
)

// CreateOrganization .
func (m *Model) CreateOrganization(organization *Organization) error {
	result := m.DB.Create(&organization)
	return result.Error
}

// UpdateOrganizationParams organization fields that available for update
type UpdateOrganizationParams struct {
	ID           uint
	UserID       uint
	Name         string `binding:"required,min=2"`
	Introduction string `binding:"required,max=128"`
	Location     string `binding:"required,max=256"`
	Language     string `binding:"required,max=32"`
}

// UpdateOrganization .
func (m *Model) UpdateOrganization(params UpdateOrganizationParams) (*Organization, error) {
	updatedOrganization := Organization{}
	result := m.DB.
		Where("id = ?", params.ID).
		Where("owner = ?", params.UserID).
		Where("status = ?", OrganizationStatusOK).
		Take(&updatedOrganization)
	if result.Error != nil {
		return nil, result.Error
	}
	if params.Name != updatedOrganization.Name {
		updatedOrganization.Name = params.Name
	}
	if params.Introduction != updatedOrganization.Introduction {
		updatedOrganization.Introduction = params.Introduction
	}
	if params.Location != updatedOrganization.Location {
		updatedOrganization.Location = params.Location
	}
	if params.Language != updatedOrganization.Language {
		updatedOrganization.Language = params.Language
	}
	err := m.DB.Save(&updatedOrganization).Error
	return &updatedOrganization, err
}

// DeleteOrganizationParams .
type DeleteOrganizationParams struct {
	ID     uint
	UserID uint
}

// DeleteOrganization .
func (m *Model) DeleteOrganization(params DeleteOrganizationParams) error {
	deletedOrganization := Organization{}
	err := m.DB.
		Where("id = ?", params.ID).
		Where("owner = ?", params.UserID).
		Where("status <> ?", OrganizationStatusDeleted).
		Take(&deletedOrganization).
		Error
	if err != nil {
		return err
	}
	deletedOrganization.Status = OrganizationStatusDeleted
	err = m.DB.Save(&deletedOrganization).Error
	if err != nil {
		return err
	}
	result := m.DB.Delete(&deletedOrganization)
	return result.Error
}

// ListOrganizationParams .
type ListOrganizationParams struct {
	PaginationParams
	UserID uint `binding:"-"`
}

// ListOrganization .
func (m *Model) ListOrganization(params ListOrganizationParams) ([]Organization, *Pagination, error) {
	var organizations []Organization
	pagination := &Pagination{
		StartFrom: params.StartFrom,
		PageSize:  params.PageSize,
	}
	query := m.DB.
		Model(&Organization{}).
		Order("id desc").
		Where("owner = ?", params.UserID).
		Where("status = ?", OrganizationStatusOK)
	err := query.Count(&pagination.Total).Error
	if err != nil {
		return nil, nil, err
	}

	err = query.
		Where("id > ?", params.StartFrom).
		Limit(params.PageSize).
		Find(&organizations).
		Error
	if err == nil && len(organizations) > 0 {
		pagination.NextFrom = organizations[0].ID
	}
	return organizations, pagination, err
}
