package model

import (
	"time"

	"gorm.io/gorm"
)

// Match .
type Match struct {
	gorm.Model

	RoundID    uint       `json:"roundId"`
	TableIndex uint       `json:"tableIndex"`
	RefereeID  uint       `json:"refereeId"`
	HomeTeamID uint       `json:"homeTeamId"`
	HomeTeam   Team       `gorm:"-" json:"homeTeam"`
	AwayTeamID uint       `json:"awayTeamId"`
	AwayTeam   Team       `gorm:"-" json:"awayTeam"`
	Status     uint16     `json:"status"`
	HomePoint  uint16     `json:"homePoint"`
	AwayPoint  uint16     `json:"awayPoint"`
	StartedAt  *time.Time `json:"startedAt"`
	FinishedAt *time.Time `json:"finishedAt"`

	Predictions string `json:"predictions,omitempty"`
	Plays       []Play `json:"plays,omitempty"`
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
func (m Match) Winner() *uint {
	if m.IsFinished() {
		if m.HomePoint > m.AwayPoint {
			return &m.HomeTeamID
		} else if m.HomePoint < m.AwayPoint {
			return &m.AwayTeamID
		}
	}

	return nil
}

// CreateMatches .
func (m *Model) CreateMatches(matches []Match) error {
	// TODO: predict
	return m.DB.Create(&matches).Error
}
