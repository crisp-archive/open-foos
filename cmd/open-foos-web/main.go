package main

import (
	"flag"

	"github.com/crispgm/open-foos/internal/app"
	"github.com/gin-gonic/gin"
)

var (
	path string

	// default port
	port        = ":80"
	defaultPath = "./conf/dev.yaml"
)

func main() {
	flag.StringVar(&path, "conf", defaultPath, "Conf Path")
	flag.Parse()

	var appl app.Application
	var err error
	err = appl.Init(path)
	if err != nil {
		panic(err)
	}
	r := gin.Default()
	appl.LoadRoutes(r)
	conf := appl.Conf()
	if len(conf.HTTP.Port) != 0 {
		port = conf.HTTP.Port
	}
	err = r.Run(port)
	if err != nil {
		panic(err)
	}
}
