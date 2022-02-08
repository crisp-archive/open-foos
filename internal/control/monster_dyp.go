package control

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/crispgm/open-foos/internal/model"
)

// MonsterDYP implements MonsterDYP game
type MonsterDYP struct {
	ctx  context.Context
	lock sync.RWMutex

	event    model.Event
	players  []model.Player
	settings MonsterDYPSettings

	curRound         uint
	rounds           []model.Round
	activePlayers    []model.Player
	activePlayerData map[uint]MonsterDYPPlayerData

	leaderboard model.Leaderboard
	playerStats map[uint]model.PlayerStat

	debug bool
}

// MonsterDYPSettings .
type MonsterDYPSettings struct {
	// this will take player position into consideration, and randomize based on that
	// otherwise, it will make every players play against each other
	RespectPosition bool
}

// MonsterDYPPlayerData .
type MonsterDYPPlayerData struct {
	Played        uint
	PlayedAsFront uint
	PlayedAsBack  uint
	Weight        int
	PlayedWith    map[uint]uint
}

// New create a new game context
func (g *MonsterDYP) New(event model.Event) error {
	g.event = event
	var settings MonsterDYPSettings
	err := json.Unmarshal([]byte(event.ModeSpecificSettings), &settings)
	if err != nil {
		// TODO: log
	}
	g.settings = settings

	g.lock.RLock()
	defer g.lock.RUnlock()
	g.activePlayers = g.event.Players
	g.activePlayerData = make(map[uint]MonsterDYPPlayerData)
	for _, p := range g.activePlayers {
		var data MonsterDYPPlayerData
		data.PlayedWith = make(map[uint]uint)
		g.activePlayerData[p.ID] = data
	}
	g.shufflePlayers()
	g.curRound = 0
	g.playerStats = make(map[uint]model.PlayerStat)
	rand.Seed(time.Now().UnixNano())

	return nil
}

// Reload reload event data for settings' or players' changes
func (g *MonsterDYP) Reload(event model.Event) error {
	var settings MonsterDYPSettings
	err := json.Unmarshal([]byte(event.ModeSpecificSettings), &settings)
	if err != nil {
		// TODO: log
	}
	g.settings = settings

	// TODO: load game data
	return nil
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
		Round:   g.curRound,
		Matches: []model.Match{},
	}
	// TODO: CreateRound()

	// get matches
	for i := 0; i < numOfMatches; i++ {
		match := g.getNextMatch()
		if match == nil {
			continue
		}
		round.Matches = append(round.Matches, *match)
		g.play(match.HomeTeam, match.AwayTeam)
	}

	// assign tables
	numOfTables := int(g.event.NumOfTable)
	for i := range round.Matches {
		round.Matches[i].TableIndex = uint(i % numOfTables)
	}

	g.rounds = append(g.rounds, round)

	// TODO: round.Save()
	return &round, nil
}

func (g *MonsterDYP) shufflePlayers() {
	rand.Shuffle(len(g.activePlayers), func(i, j int) {
		g.activePlayers[i], g.activePlayers[j] = g.activePlayers[j], g.activePlayers[i]
	})
}

// Assigning Rules
// 1. Try to respect player roles (All/Front/Back).
func (g *MonsterDYP) getNextMatch() *model.Match {
	// find players
	if g.settings.RespectPosition {
		// group with roles
		var almightyPlayers []model.Player
		var frontPlayers []model.Player
		var backPlayers []model.Player
		for _, player := range g.activePlayers {
			if player.Position == model.PlayerPositionAll {
				almightyPlayers = append(almightyPlayers, player)
			} else if player.Position == model.PlayerPositionFront {
				frontPlayers = append(frontPlayers, player)
			} else if player.Position == model.PlayerPositionBack {
				backPlayers = append(backPlayers, player)
			}
		}
		// firstly, check whether it's available for respecting roles
		if canRespectPosition(len(almightyPlayers), len(frontPlayers), len(backPlayers)) {
			match := g.balanceAndPick(almightyPlayers, frontPlayers, backPlayers)
			return match
		}
	}
	// random pick players to make them player against each other with average times
	match := g.balanceAndPick(g.activePlayers, []model.Player{}, []model.Player{})
	return match
}

func (g *MonsterDYP) balanceAndPick(all, f, b []model.Player) *model.Match {
	// balancing balance
	fronts, backs := g.balanceGroups(all, f, b)
	// pick the least weight and good sequence player of each position
	p1, p3 := g.pickPlayers(fronts)
	p2, p4 := g.pickPlayers(backs)
	match := model.Match{
		HomeTeam: model.Team{
			Player1: p1.ID,
			Player2: p2.ID,
		},
		AwayTeam: model.Team{
			Player1: p3.ID,
			Player2: p4.ID,
		},
	}
	return &match
}

func canRespectPosition(all, front, back int) bool {
	return all+front >= back && all+back >= front
}

func (g *MonsterDYP) balanceGroups(all, f, b []model.Player) (front []model.Player, back []model.Player) {
	front = append(front, f...)
	back = append(back, b...)
	groupSize := (len(all) + len(f) + len(b)) / 2
	fSize := groupSize - len(b)
	rand.Shuffle(len(all), func(i, j int) {
		all[i], all[j] = all[j], all[i]
	})
	back = append(back, all[0:fSize]...)
	front = append(front, all[fSize:]...)
	return front, back
}

func (g *MonsterDYP) pickPlayers(players []model.Player) (model.Player, model.Player) {
	sort.SliceStable(players, func(i, j int) bool {
		data1 := g.activePlayerData[players[i].ID]
		data2 := g.activePlayerData[players[j].ID]
		if data1.Weight < data2.Weight {
			return true
		}
		return false
	})
	if g.debug {
		var weights []string
		for _, p := range players {
			weights = append(weights, fmt.Sprintf("%d", g.activePlayerData[p.ID].Weight))
		}
		fmt.Println(strings.Join(weights, ","))
	}
	return players[0], players[1]
}

func (g *MonsterDYP) play(t1, t2 model.Team) {
	g.lock.RLock()
	defer g.lock.RUnlock()

	t1p1 := t1.Player1
	t1p2 := t1.Player2
	t2p1 := t2.Player1
	t2p2 := t2.Player2
	if data, ok := g.activePlayerData[t1p1]; ok {
		data.Played++
		data.Weight++
		data.PlayedAsFront++
		data.PlayedWith[t2p1]++
		data.PlayedWith[t2p2]++
		g.activePlayerData[t1p1] = data
	}
	if data, ok := g.activePlayerData[t1p2]; ok {
		data.Played++
		data.Weight++
		data.PlayedAsBack++
		data.PlayedWith[t2p1]++
		data.PlayedWith[t2p2]++
		g.activePlayerData[t1p2] = data
	}
	if data, ok := g.activePlayerData[t2p1]; ok {
		data.Played++
		data.Weight++
		data.PlayedAsFront++
		data.PlayedWith[t1p1]++
		data.PlayedWith[t1p2]++
		g.activePlayerData[t2p1] = data
	}
	if data, ok := g.activePlayerData[t2p2]; ok {
		data.Played++
		data.Weight++
		data.PlayedAsBack++
		data.PlayedWith[t1p1]++
		data.PlayedWith[t1p2]++
		g.activePlayerData[t2p2] = data
	}
}

// SubmitResult .
func (g *MonsterDYP) SubmitResult(match *model.Match) {
}

// Statistics of the event
func (g *MonsterDYP) Statistics() (model.Leaderboard, map[uint]model.PlayerStat) {
	return g.leaderboard, g.playerStats
}

// Finish .
func (g *MonsterDYP) Finish() {
}
