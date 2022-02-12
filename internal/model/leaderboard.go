package model

import "gorm.io/gorm"

// Leaderboard event leaderboard
type Leaderboard struct {
	gorm.Model

	// belongs to an event
	EventID uint

	PlayerID uint
	Stats    PlayerStat
}
