package control

import (
	"testing"

	"github.com/crispgm/open-foos/internal/model"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestNewMonsterDYP(t *testing.T) {
	var g MonsterDYP
	players := []model.Player{
		{
			Model: gorm.Model{
				ID: 1,
			},
			FirstName: "Player",
			LastName:  "1",
		},
		{
			Model: gorm.Model{
				ID: 2,
			},
			FirstName: "Player",
			LastName:  "2",
		},
		{
			Model: gorm.Model{
				ID: 3,
			},
			FirstName: "Player",
			LastName:  "3",
		},
		{
			Model: gorm.Model{
				ID: 4,
			},
			FirstName: "Player",
			LastName:  "4",
		},
		{
			Model: gorm.Model{
				ID: 5,
			},
			FirstName: "Player",
			LastName:  "5",
		},
	}
	event := model.Event{
		Name:    "test",
		Players: players,
	}
	g.New(event, nil)
	assert.Equal(t, "test", g.event.Name)
	assert.Len(t, g.event.Players, len(players))
	assert.Len(t, g.activePlayers, len(players))
	// should shuffle
	t.Log(g.activePlayers)
}
