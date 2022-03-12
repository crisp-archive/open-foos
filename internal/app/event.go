package app

import (
	"encoding/json"
	"strconv"

	"github.com/crispgm/open-foos/internal/control"
	"github.com/crispgm/open-foos/internal/model"
)

// ListEvent .
func ListEvent(wr *WebRequest) {
	var params model.ListEventParams
	err := wr.c.BindQuery(&params)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	params.UserID = wr.user.ID
	events, pagination, err := model.NewModel(wr.db).ListEvent(params)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	wr.Response.Data = events
	wr.Response.Pagination = pagination
}

// CreateEvent creates an event and attach with game mode specific process
func CreateEvent(wr *WebRequest) {
	var event model.Event
	err := wr.c.BindJSON(&event)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	if !event.IsValid() {
		wr.Response.Message = "Invalid game mode or participant type"
		return
	}
	event.CreatedBy = wr.user.ID
	event.Owner = wr.user.ID
	event.Status = model.EventStatusOK
	// mode specific settings
	if event.GameMode == model.MonsterDYP {
		var settings control.MonsterDYPSettings
		err := json.Unmarshal([]byte(event.ModeSpecificSettings), &settings)
		if err != nil {
			wr.Response.Message = err.Error()
			return
		}
		s, err := json.Marshal(settings)
		if err != nil {
			wr.Response.Message = err.Error()
			return
		}
		event.ModeSpecificSettings = string(s)
	}
	// save
	err = model.NewModel(wr.db).CreateEvent(&event)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	wr.Response.Data = event
}

// UpdateEvent updates event attributes, game mode and participant type are not allowed to update.
func UpdateEvent(wr *WebRequest) {
	eventID, err := strconv.Atoi(wr.c.Param("id"))
	if eventID <= 0 || err != nil {
		wr.Response.Message = "Invalid Event ID"
		return
	}
	var params model.UpdateEventParams
	err = wr.c.BindJSON(&params)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	params.ID = uint(eventID)
	params.UserID = wr.user.ID
	updatedEvent, err := model.NewModel(wr.db).UpdateEvent(params)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
	wr.Response.Data = updatedEvent
}

// DeleteEvent .
func DeleteEvent(wr *WebRequest) {
	eventID, err := strconv.Atoi(wr.c.Param("id"))
	if eventID <= 0 || err != nil {
		wr.Response.Message = "Invalid Event ID"
		return
	}
	var params model.DeleteEventParams
	params.ID = uint(eventID)
	params.UserID = wr.user.ID
	err = model.NewModel(wr.db).DeleteEvent(params)
	if err != nil {
		wr.Response.Message = err.Error()
		return
	}
}
