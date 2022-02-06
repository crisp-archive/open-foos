package model

import (
	"time"

	"gorm.io/gorm"
)

// Match .
type Match struct {
	gorm.Model

	RoundID    uint
	TableIndex uint
	RefereeID  uint
	HomeTeam   Team
	AwayTeam   Team
	Status     uint16
	HomePoint  uint16
	AwayPoint  uint16
	StartedAt  *time.Time
	FinishedAt *time.Time

	Predictions string
	Plays       []Play
}

// Match status
const (
	MatchStatusOK = iota + 1
	MatchStatusDeleted
	MatchStatusFinished
	MatchStatusCancelled
)

// IsFinished .
func (m Match) IsFinished() bool {
	return m.Status == MatchStatusFinished
}

// Winner get the winner
func (m Match) Winner() *Team {
	if m.IsFinished() {
		if m.HomePoint > m.AwayPoint {
			return &m.HomeTeam
		} else if m.HomePoint < m.AwayPoint {
			return &m.AwayTeam
		}
	}

	return nil
}
