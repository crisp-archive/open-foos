package control

import (
	"errors"

	"github.com/crispgm/open-foos/internal/model"
)

// Controller game controller interface
type Controller interface {
	// New game
	// - event: basic info
	// - extra: game specific data
	New(event model.Event) error
	Reload(event model.Event) error
	// Next round
	// for multiple rounds events (e.g. MonsterDYP), it will generate next round with multiple matches.
	// for other events (elimination), it generates next stage.
	NextRound() (*model.Round, error)
	// Submit result
	// This will update in-game data
	SubmitResult(match *model.Match)
	// Real-time statistics
	Statistics() (model.Leaderboard, map[uint]model.PlayerStat)
	// Finish game
	Finish()
}

// Errors
var (
	ErrNotEnoughPlayers = errors.New("not enough players")
)
