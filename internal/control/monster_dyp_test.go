package control

import (
	"fmt"
	"testing"

	"github.com/crispgm/open-foos/internal/model"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func newMonsterDYP() *MonsterDYP {
	var g MonsterDYP
	players := []model.Player{
		{
			Model: gorm.Model{
				ID: 1,
			},
			FirstName: "Player",
			LastName:  "1",
			Position:  model.PlayerPositionAll,
		},
		{
			Model: gorm.Model{
				ID: 2,
			},
			FirstName: "Player",
			LastName:  "2",
			Position:  model.PlayerPositionAll,
		},
		{
			Model: gorm.Model{
				ID: 3,
			},
			FirstName: "Player",
			LastName:  "3",
			Position:  model.PlayerPositionAll,
		},
		{
			Model: gorm.Model{
				ID: 4,
			},
			FirstName: "Player",
			LastName:  "4",
			Position:  model.PlayerPositionFront,
		},
		{
			Model: gorm.Model{
				ID: 5,
			},
			FirstName: "Player",
			LastName:  "5",
			Position:  model.PlayerPositionBack,
		},
		{
			Model: gorm.Model{
				ID: 6,
			},
			FirstName: "Player",
			LastName:  "6",
			Position:  model.PlayerPositionBack,
		},
	}
	event := model.Event{
		Name:    "test",
		Players: players,
	}
	g.New(event)
	return &g
}

func TestNewMonsterDYP(t *testing.T) {
	g := newMonsterDYP()
	assert.Equal(t, "test", g.event.Name)
	assert.Len(t, g.event.Players, len(g.players))
	assert.Len(t, g.activePlayers, len(g.players))
	// should shuffle
	t.Log(g.activePlayers)
}

func TestCanRespectPosition(t *testing.T) {
	assert.True(t, canRespectPosition(5, 1, 2))
	assert.True(t, canRespectPosition(5, 1, 6))
	assert.False(t, canRespectPosition(1, 5, 2))
}

func TestBalanceGroups(t *testing.T) {
	g := newMonsterDYP()
	all := []model.Player{
		{
			Model: gorm.Model{
				ID: 1,
			},
			FirstName: "Player",
			LastName:  "1",
			Position:  model.PlayerPositionAll,
		},
		{
			Model: gorm.Model{
				ID: 2,
			},
			FirstName: "Player",
			LastName:  "2",
			Position:  model.PlayerPositionAll,
		},
		{
			Model: gorm.Model{
				ID: 3,
			},
			FirstName: "Player",
			LastName:  "3",
			Position:  model.PlayerPositionAll,
		},
	}

	front := []model.Player{
		{
			Model: gorm.Model{
				ID: 4,
			},
			FirstName: "Player",
			LastName:  "4",
			Position:  model.PlayerPositionFront,
		},
	}

	back := []model.Player{
		{
			Model: gorm.Model{
				ID: 5,
			},
			FirstName: "Player",
			LastName:  "5",
			Position:  model.PlayerPositionBack,
		},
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
	for p, d := range g.activePlayerData {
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
	for p, d := range g.activePlayerData {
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
	for p, d := range g.activePlayerData {
		t.Log("ID:", p, "p:", d.Played, "w:", d.Weight, "f:", d.PlayedAsFront, "b:", d.PlayedAsBack)
	}
}
