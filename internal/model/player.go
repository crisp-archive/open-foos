package model

import (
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

// PlayerStat statistics data of a player
type PlayerStat struct {
	gorm.Model

	PlayerID uint    `json:"playerID"`
	Played   int     `json:"played"`
	Won      int     `json:"won"`
	Draw     int     `json:"draw"`
	Lost     int     `json:"lost"`
	WinRate  float32 `json:"winRate"`
	ELORank  float64 `json:"eloRank"`
}
