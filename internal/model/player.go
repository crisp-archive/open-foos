package model

import (
	"time"

	"gorm.io/gorm"
)

// Player a foosball player
type Player struct {
	gorm.Model

	Email         string
	Name          string
	Nationality   string
	Organizations []Organization
}

// StatData statistics data
type StatData struct {
	gorm.Model

	PlayerID int64
	Played   int
	Won      int
	Draw     int
	Lost     int
	WinRate  float32
	ELORank  float64
}
