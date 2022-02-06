package control

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/crispgm/open-foos/internal/model"
)

// MonsterDYP implements MonsterDYP game
type MonsterDYP struct {
	ctx context.Context

	event   model.Event
	players []model.Player
	data    interface{} // TODO: it should be structured

	curRound      uint
	rounds        []model.Round
	activePlayers []model.Player

	leaderboard model.Leaderboard
	playerStats map[uint]model.PlayerStat
}

// MonsterDYPPlayerData .
type MonsterDYPPlayerData struct {
	Played     uint
	PlayedWith map[uint]uint
}

// New create a new game context
func (g *MonsterDYP) New(event model.Event, data interface{}) {
	g.event = event
	g.data = data

	g.activePlayers = g.event.Players
	g.shufflePlayers()
	g.curRound = 0
	g.playerStats = make(map[uint]model.PlayerStat)
}

// NextRound get next round
func (g *MonsterDYP) NextRound() (*model.Round, error) {
	numOfPlayers := len(g.activePlayers)
	// at least 4 active players
	if numOfPlayers < 4 {
		return nil, ErrNotEnoughPlayers
	}
	numOfMatches := int(numOfPlayers / 2)

	g.curRound++
	round := model.Round{
		Name:    fmt.Sprintf("Round #%d", g.curRound),
		Matches: []model.Match{},
	}
	// TODO: real create round with model

	for i := 0; i < numOfMatches; i++ {
		round.Matches = append(round.Matches, g.getNextMatches())
	}

	// assign tables
	numOfTables := int(g.event.NumOfTable)
	for i := range round.Matches {
		round.Matches[i].TableIndex = uint(i % numOfTables)
	}

	g.rounds = append(g.rounds, round)

	// TODO: save them all
	return &round, nil
}

func (g *MonsterDYP) shufflePlayers() {
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(g.activePlayers), func(i, j int) {
		g.activePlayers[i], g.activePlayers[j] = g.activePlayers[j], g.activePlayers[i]
	})
}

func (g *MonsterDYP) getNextMatches() model.Match {
	return model.Match{}
}
