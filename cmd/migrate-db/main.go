package main

import (
	"os"

	"github.com/crispgm/open-foos/internal/app"
	"github.com/crispgm/open-foos/internal/infra"
	"github.com/crispgm/open-foos/internal/model"
)

const defaultPath = "./conf/dev.yaml"

// AutoMigrator of gorm
func main() {
	var appl app.Application
	var err error
	path := defaultPath
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}
	err = appl.Init(path)
	if err != nil {
		panic(err)
	}
	conf := appl.Conf()
	db, err := infra.LoadDB(conf.DB)
	if err != nil {
		panic(err)
	}
	err = db.Set("gorm:table_options", "ENGINE=InnoDB").
		AutoMigrate(
			&model.Organization{},
			&model.Event{},
			&model.EventData{},
			&model.Player{},
			&model.PlayerStat{},
			&model.EventPlayer{},
			&model.Team{},
			&model.Round{},
			&model.Play{},
			&model.Match{},
		)
	if err != nil {
		panic(err)
	}
}
