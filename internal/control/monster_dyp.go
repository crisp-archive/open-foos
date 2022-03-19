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
	m    *model.Model

	event    model.Event
	settings MonsterDYPSettings

	curRound      uint
	rounds        []model.Round
	activePlayers []model.EventPlayer
	players       []model.EventPlayer
	playerData    map[uint]MonsterDYPPlayerData

	leaderboard []model.PlayerStat
	playerStats map[uint]model.PlayerStat

	debug  bool
	dryRun bool
}

// MonsterDYPSettings which implements ModeSetting interface
type MonsterDYPSettings struct {
	// this will take player position into consideration, and randomize based on that
	// otherwise, it will make every players play against each other
	RespectPosition bool `json:"respectPosition"`
}

// MonsterDYPPlayerData .
type MonsterDYPPlayerData struct {
	Played        uint
	PlayedAsFront uint
	PlayedAsBack  uint
	Weight        int
	PlayedWith    map[uint]uint
}

// Load loads a game context
func (g *MonsterDYP) Load(m *model.Model, event model.Event) error {
	g.m = m
	g.event = event
	err := json.Unmarshal([]byte(event.ModeSpecificSettings), &g.settings)
	if err != nil {
		return err
	}

	g.lock.RLock()
	defer g.lock.RUnlock()

	// active players
	for _, p := range g.event.EventPlayers {
		g.players = append(g.players, p)
		if p.Status == model.EventPlayerStatusOK {
			g.activePlayers = append(g.activePlayers, p)
		}
	}
	g.shufflePlayers()

	// load rounds
	if len(g.event.Rounds) > 0 {
		g.curRound = g.event.Rounds[len(g.event.Rounds)-1].Round
	}

	// load event player data
	g.playerStats = make(map[uint]model.PlayerStat)
	g.playerData = make(map[uint]MonsterDYPPlayerData)
	if len(g.event.Data) > 0 {
		err = json.Unmarshal([]byte(g.event.Data[len(g.event.Data)-1].Content), &g.playerData)
		if err != nil {
			return err
		}
	} else {
		for _, p := range g.activePlayers {
			var data MonsterDYPPlayerData
			data.PlayedWith = make(map[uint]uint)
			g.playerData[p.ID] = data
		}
	}

	// random seed
	rand.Seed(time.Now().UnixNano())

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
		EventID: g.event.ID,
		Status:  model.RoundStatusOK,
		Name:    fmt.Sprintf("Round #%d", g.curRound),
		Round:   g.curRound,
		Matches: []model.Match{},
	}

	// get matches
	for i := 0; i < numOfMatches; i++ {
		match := g.getNextMatch()
		if match == nil {
			continue
		}
		round.Matches = append(round.Matches, *match)
		g.play(match.HomeTeam, match.AwayTeam)
	}

	// save round
	g.rounds = append(g.rounds, round)
	if !g.dryRun {
		err := g.m.CreateRound(&round)
		if err != nil {
			return nil, err
		}
		// assign tables
		numOfTables := int(g.event.NumOfTable)
		for idx := range round.Matches {
			round.Matches[idx].ID = 0
			round.Matches[idx].TableIndex = uint(idx % numOfTables)
			round.Matches[idx].RoundID = round.ID
			// TODO: predict
		}
		err = g.m.CreateMatches(round.Matches)
		return &round, err
	}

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
		var almightyPlayers []model.EventPlayer
		var frontPlayers []model.EventPlayer
		var backPlayers []model.EventPlayer
		for _, player := range g.activePlayers {
			if player.Player.Position == model.PlayerPositionAll {
				almightyPlayers = append(almightyPlayers, player)
			} else if player.Player.Position == model.PlayerPositionFront {
				frontPlayers = append(frontPlayers, player)
			} else if player.Player.Position == model.PlayerPositionBack {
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
	match := g.balanceAndPick(g.activePlayers, []model.EventPlayer{}, []model.EventPlayer{})
	return match
}

func (g *MonsterDYP) balanceAndPick(all, f, b []model.EventPlayer) *model.Match {
	// balancing balance
	fronts, backs := g.balanceGroups(all, f, b)
	if len(fronts) < 2 || len(backs) < 2 {
		return nil
	}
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

func (g *MonsterDYP) balanceGroups(all, f, b []model.EventPlayer) (front []model.EventPlayer, back []model.EventPlayer) {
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

func (g *MonsterDYP) pickPlayers(players []model.EventPlayer) (model.EventPlayer, model.EventPlayer) {
	sort.SliceStable(players, func(i, j int) bool {
		data1 := g.playerData[players[i].ID]
		data2 := g.playerData[players[j].ID]
		if data1.Weight < data2.Weight {
			return true
		}
		return false
	})
	if g.debug {
		var weights []string
		for _, p := range players {
			weights = append(weights, fmt.Sprintf("%d", g.playerData[p.ID].Weight))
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
	if data, ok := g.playerData[t1p1]; ok {
		data.Played++
		data.Weight++
		data.PlayedAsFront++
		data.PlayedWith[t2p1]++
		data.PlayedWith[t2p2]++
		g.playerData[t1p1] = data
	}
	if data, ok := g.playerData[t1p2]; ok {
		data.Played++
		data.Weight++
		data.PlayedAsBack++
		data.PlayedWith[t2p1]++
		data.PlayedWith[t2p2]++
		g.playerData[t1p2] = data
	}
	if data, ok := g.playerData[t2p1]; ok {
		data.Played++
		data.Weight++
		data.PlayedAsFront++
		data.PlayedWith[t1p1]++
		data.PlayedWith[t1p2]++
		g.playerData[t2p1] = data
	}
	if data, ok := g.playerData[t2p2]; ok {
		data.Played++
		data.Weight++
		data.PlayedAsBack++
		data.PlayedWith[t1p1]++
		data.PlayedWith[t1p2]++
		g.playerData[t2p2] = data
	}
}

// Statistics of the event
func (g *MonsterDYP) Statistics() ([]model.PlayerStat, map[uint]model.PlayerStat) {
	return g.leaderboard, g.playerStats
}

// Finish .
func (g *MonsterDYP) Finish() {
}
