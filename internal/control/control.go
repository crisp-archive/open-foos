package control

import (
	"errors"

	"github.com/crispgm/open-foos/internal/model"
)

// Controller game controller interface
type Controller interface {
	// Load a game
	// Whenever it's created new or updated
	Load(m *model.Model, event model.Event) error
	// Next round
	// for multiple rounds events (e.g. MonsterDYP), it will generate next round with multiple matches.
	// for other events (elimination), it generates next stage.
	NextRound() (*model.Round, error)
	// Real-time statistics
	Statistics() ([]model.PlayerStat, map[uint]model.PlayerStat)
	// Finish game
	// Final leaderboard and report
	Finish()
}

// Errors
var (
	ErrNotEnoughPlayers = errors.New("not enough players")
)

// NewController .
func NewController(mode uint16) Controller {
	switch mode {
	case model.MonsterDYP:
		return &MonsterDYP{}
	}

	return nil
}
