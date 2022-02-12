package control

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/crispgm/open-foos/internal/model"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func newEventPlayer(id uint, pos uint8) model.EventPlayer {
	return model.EventPlayer{
		Model: gorm.Model{
			ID: id,
		},
		Status: model.EventPlayerStatusOK,
		Player: model.Player{
			Model: gorm.Model{
				ID: id,
			},
			FirstName: "Player",
			LastName:  fmt.Sprintf("%d", id),
			Position:  pos,
		},
	}
}

func newMonsterDYP() *MonsterDYP {
	var g MonsterDYP
	players := []model.EventPlayer{
		newEventPlayer(1, model.PlayerPositionAll),
		newEventPlayer(2, model.PlayerPositionAll),
		newEventPlayer(3, model.PlayerPositionAll),
		newEventPlayer(4, model.PlayerPositionFront),
		newEventPlayer(5, model.PlayerPositionBack),
		newEventPlayer(6, model.PlayerPositionBack),
	}
	b, _ := json.Marshal(MonsterDYPSettings{})
	event := model.Event{
		Name:                 "test",
		ModeSpecificSettings: string(b),
		EventPlayers:         players,
	}
	g.dryRun = true
	g.Load(event)
	return &g
}

func TestNewMonsterDYP(t *testing.T) {
	g := newMonsterDYP()
	assert.Equal(t, "test", g.event.Name)
	assert.Equal(t, g.curRound, uint(0))
	assert.Len(t, g.event.EventPlayers, len(g.players))
	assert.Len(t, g.activePlayers, len(g.players))
	// should shuffle with random order
	for _, p := range g.activePlayers {
		t.Log(p.ID)
	}
}

func TestCanRespectPosition(t *testing.T) {
	assert.True(t, canRespectPosition(5, 1, 2))
	assert.True(t, canRespectPosition(5, 1, 6))
	assert.False(t, canRespectPosition(1, 5, 2))
}

func TestBalanceGroups(t *testing.T) {
	g := newMonsterDYP()
	all := []model.EventPlayer{
		newEventPlayer(1, model.PlayerPositionAll),
		newEventPlayer(2, model.PlayerPositionAll),
		newEventPlayer(3, model.PlayerPositionAll),
	}

	front := []model.EventPlayer{
		newEventPlayer(4, model.PlayerPositionFront),
	}

	back := []model.EventPlayer{
		newEventPlayer(5, model.PlayerPositionBack),
	}
	f, b := g.balanceGroups(all, front, back)
	for _, item := range f {
		t.Log(item.ID)
	}
	for _, item := range b {
		t.Log(item.ID)
	}
}

func TestMonsterDYPWithPos(t *testing.T) {
	g := newMonsterDYP()
	g.settings.RespectPosition = true
	g.event.NumOfTable = 1
	for i := 0; i < 10; i++ {
		r, err := g.NextRound()
		assert.NoError(t, err)
		assert.Equal(t, r.Name, fmt.Sprintf("Round #%d", i+1))
		t.Log(r.Name)
		for _, m := range r.Matches {
			t.Log(m.HomeTeam.Player1, m.HomeTeam.Player2, "vs", m.AwayTeam.Player1, m.AwayTeam.Player2, "at", m.TableIndex)
		}
	}
	// have some player changes
	newPlayer := newEventPlayer(7, model.PlayerPositionFront)
	g.activePlayers = append(g.activePlayers, newPlayer)
	var data MonsterDYPPlayerData
	data.Weight = g.playerData[1].Weight
	data.PlayedWith = make(map[uint]uint)
	g.playerData[newPlayer.ID] = data
	for i := 0; i < 5; i++ {
		r, err := g.NextRound()
		assert.NoError(t, err)
		assert.Equal(t, r.Name, fmt.Sprintf("Round #%d", i+11))
		t.Log(r.Name)
		for _, m := range r.Matches {
			t.Log(m.HomeTeam.Player1, m.HomeTeam.Player2, "vs", m.AwayTeam.Player1, m.AwayTeam.Player2, "at", m.TableIndex)
		}
	}
	for p, d := range g.playerData {
		t.Log("ID:", p, "p:", d.Played, "w:", d.Weight, "f:", d.PlayedAsFront, "b:", d.PlayedAsBack)
	}
}

func TestMonsterDYPWithoutPos(t *testing.T) {
	g := newMonsterDYP()
	g.event.NumOfTable = 1
	for i := 0; i < 10; i++ {
		r, err := g.NextRound()
		assert.NoError(t, err)
		assert.Equal(t, r.Name, fmt.Sprintf("Round #%d", i+1))
		t.Log(r.Name)
		for _, m := range r.Matches {
			t.Log(m.HomeTeam.Player1, m.HomeTeam.Player2, "vs", m.AwayTeam.Player1, m.AwayTeam.Player2, "at", m.TableIndex)
		}
	}
	for p, d := range g.playerData {
		t.Log("ID:", p, "p:", d.Played, "w:", d.Weight, "f:", d.PlayedAsFront, "b:", d.PlayedAsBack)
	}
}

func TestMonsterDYPWithPosMultipleTable(t *testing.T) {
	g := newMonsterDYP()
	g.settings.RespectPosition = true
	g.event.NumOfTable = 2
	for i := 0; i < 10; i++ {
		r, err := g.NextRound()
		assert.NoError(t, err)
		assert.Equal(t, r.Name, fmt.Sprintf("Round #%d", i+1))
		t.Log(r.Name)
		for _, m := range r.Matches {
			t.Log(m.HomeTeam.Player1, m.HomeTeam.Player2, "vs", m.AwayTeam.Player1, m.AwayTeam.Player2, "at", m.TableIndex)
		}
	}
	for p, d := range g.playerData {
		t.Log("ID:", p, "p:", d.Played, "w:", d.Weight, "f:", d.PlayedAsFront, "b:", d.PlayedAsBack)
	}
}
