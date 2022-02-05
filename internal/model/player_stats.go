package model

import (
	"fmt"

	"gorm.io/gorm"
)

// PlayerStat statistics data of a player
// A new stat is created after a player finishes an event
// However, it does not belong to Player-Event relation
type PlayerStat struct {
	gorm.Model

	// belongs to a player
	PlayerID uint `json:"playerID"`

	Played   uint `json:"played"`
	Won      uint `json:"won"`
	Draw     uint `json:"draw"`
	Lost     uint `json:"lost"`
	HomeWon  uint `json:"homeWon"`
	HomeDraw uint `json:"homeDraw"`
	HomeLost uint `json:"homeLost"`
	AwayWon  uint `json:"awayWon"`
	AwayDraw uint `json:"awayDraw"`
	AwayLost uint `json:"awayLost"`

	// Goals
	Goals           uint `json:"goals"`
	GoalsIn         uint `json:"goalsIn"`
	GoalsGap        uint `json:"goalsGap"`
	GoalsGapPerWon  uint `json:"goalsGapPerWon"`
	GoalsGapPerLost uint `json:"goalsGapPerLost"`

	// Time
	TimePlayed       uint `json:"timePlayed"`
	TimePerGame      uint `json:"timePerGame"`
	ShortestGameTime uint `json:"shortestGameTime"`
	LongestGameTime  uint `json:"longestGameTime"`

	// Ranking
	WinRate     float64 `gorm:"win_rate;not null" json:"-"`
	WinRateText string  `gorm:"-" json:"winRate"`
	ELORank     float64 `gorm:"elo_rank;not null" json:"-"`
	ELORankText string  `gorm:"-" json:"eloRank"`
}

// Format .
func (ps *PlayerStat) Format() {
	ps.WinRateText = fmt.Sprintf("%.2f", ps.WinRate)
	ps.ELORankText = fmt.Sprintf("%d", uint(ps.ELORank))
}
