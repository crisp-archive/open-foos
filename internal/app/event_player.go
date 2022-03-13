package app

import (
	"strconv"

	"github.com/crispgm/open-foos/internal/model"
)

// ListEventPlayers .
func ListEventPlayers(wr *WebRequest) {}

// CreateEventPlayer .
func CreateEventPlayer(wr *WebRequest) {
	eventID, err := strconv.Atoi(wr.c.Param("id"))
	if eventID <= 0 || err != nil {
		wr.Response.Message = "Invalid Event ID"
		return
	}
	playerID, err := strconv.Atoi(wr.c.Param("pid"))
	if playerID <= 0 || err != nil {
		wr.Response.Message = "Invalid player ID"
		return
	}
	var eplayer model.EventPlayer
	eplayer.PlayerID = uint(playerID)
	eplayer.EventID = uint(eventID)
	err = model.NewModel(wr.db).CreateEventPlayer(&eplayer)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	wr.Response.Data = eplayer
}

// DeleteEventPlayer .
func DeleteEventPlayer(wr *WebRequest) {
	eventID, err := strconv.Atoi(wr.c.Param("id"))
	if eventID <= 0 || err != nil {
		wr.Response.Message = "Invalid Event ID"
		return
	}
	playerID, err := strconv.Atoi(wr.c.Param("pid"))
	if playerID <= 0 || err != nil {
		wr.Response.Message = "Invalid player ID"
		return
	}
	var params model.DeleteEventPlayerParams
	params.EventID = uint(eventID)
	params.PlayerID = uint(playerID)
	err = model.NewModel(wr.db).DeleteEventPlayer(params)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
}

// ActivateEventPlayer .
func ActivateEventPlayer(wr *WebRequest) {
	eventID, err := strconv.Atoi(wr.c.Param("id"))
	if eventID <= 0 || err != nil {
		wr.Response.Message = "Invalid Event ID"
		return
	}
	playerID, err := strconv.Atoi(wr.c.Param("pid"))
	if playerID <= 0 || err != nil {
		wr.Response.Message = "Invalid player ID"
		return
	}
	var params model.UpdateEventPlayerParams
	params.EventID = uint(eventID)
	params.PlayerID = uint(playerID)
	params.Status = model.EventPlayerStatusOK
	eventPlayer, err := model.NewModel(wr.db).UpdateEventPlayer(params)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	wr.Response.Data = eventPlayer
}

// DeactivateEventPlayer .
func DeactivateEventPlayer(wr *WebRequest) {
	eventID, err := strconv.Atoi(wr.c.Param("id"))
	if eventID <= 0 || err != nil {
		wr.Response.Message = "Invalid Event ID"
		return
	}
	playerID, err := strconv.Atoi(wr.c.Param("pid"))
	if playerID <= 0 || err != nil {
		wr.Response.Message = "Invalid player ID"
		return
	}
	var params model.UpdateEventPlayerParams
	params.EventID = uint(eventID)
	params.PlayerID = uint(playerID)
	params.Status = model.EventPlayerStatusDeactivated
	eventPlayer, err := model.NewModel(wr.db).UpdateEventPlayer(params)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	wr.Response.Data = eventPlayer
}
