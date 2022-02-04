package app

import (
	"strconv"

	"github.com/crispgm/open-foos/internal/model"
)

// ListOrganization .
func ListOrganization(wr *WebRequest) {
	var params model.ListOrganizationParams
	err := wr.c.BindQuery(&params)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	params.UserID = wr.user.ID
	organizations, pagination, err := model.NewModel(wr.db).ListOrganization(params)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	wr.Response.Data = organizations
	wr.Response.Pagination = pagination
}

// CreateOrganization .
func CreateOrganization(wr *WebRequest) {
	var organization model.Organization
	err := wr.c.BindJSON(&organization)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	organization.CreatedBy = wr.user.ID
	organization.Owner = wr.user.ID
	organization.Status = model.OrganizationStatusOK
	err = model.NewModel(wr.db).CreateOrganization(&organization)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	wr.Response.Data = organization
}

// UpdateOrganization .
func UpdateOrganization(wr *WebRequest) {
	organizationID, err := strconv.Atoi(wr.c.Param("id"))
	if organizationID <= 0 || err != nil {
		wr.Response.Message = "Invalid Organization ID"
		return
	}
	var organization model.UpdateOrganizationParams
	err = wr.c.BindJSON(&organization)
	if err != nil {
		wr.Response.Message = err.Error()
	}
	organization.ID = uint(organizationID)
	organization.UserID = wr.user.ID
	updatedOrganization, err := model.NewModel(wr.db).UpdateOrganization(organization)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	wr.Response.Data = updatedOrganization
}

// DeleteOrganization .
func DeleteOrganization(wr *WebRequest) {
	organizationID, err := strconv.Atoi(wr.c.Param("id"))
	if organizationID <= 0 || err != nil {
		wr.Response.Message = "Invalid Organization ID"
	}
	var organization model.DeleteOrganizationParams
	organization.ID = uint(organizationID)
	organization.UserID = wr.user.ID
	err = model.NewModel(wr.db).DeleteOrganization(organization)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
}
