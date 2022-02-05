package app

import (
	"strconv"

	"github.com/crispgm/open-foos/internal/model"
)

// ListPlayer .
func ListPlayer(wr *WebRequest) {
	var params model.ListPlayerParams
	err := wr.c.BindQuery(&params)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	events, pagination, err := model.NewModel(wr.db).ListPlayer(params)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	wr.Response.Data = events
	wr.Response.Pagination = pagination
}

// CreatePlayer .
func CreatePlayer(wr *WebRequest) {
	var player model.Player
	err := wr.c.BindJSON(&player)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	player.CreatedBy = wr.user.ID
	player.Status = model.EventStatusOK
	err = model.NewModel(wr.db).CreatePlayer(&player)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	wr.Response.Data = player
}

// UpdatePlayer .
func UpdatePlayer(wr *WebRequest) {
	playerID, err := strconv.Atoi(wr.c.Param("id"))
	if playerID <= 0 || err != nil {
		wr.Response.Message = "Invalid Player ID"
		return
	}
	var params model.UpdatePlayerParams
	err = wr.c.BindJSON(&params)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	params.ID = uint(playerID)
	params.UserID = wr.user.ID
	updatedPlayer, err := model.NewModel(wr.db).UpdatePlayer(params)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	wr.Response.Data = updatedPlayer
}

// DeletePlayer .
func DeletePlayer(wr *WebRequest) {
	playerID, err := strconv.Atoi(wr.c.Param("id"))
	if playerID <= 0 || err != nil {
		wr.Response.Message = "Invalid Player ID"
		return
	}
	var params model.DeletePlayerParams
	params.ID = uint(playerID)
	params.UserID = wr.user.ID
	err = model.NewModel(wr.db).DeletePlayer(params)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
}
