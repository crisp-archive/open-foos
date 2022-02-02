package main

import (
	"flag"

	"github.com/crispgm/open-foos/internal/app"
	"github.com/crispgm/open-foos/internal/infra"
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

	conf, err := infra.LoadFrom(path)
	if err != nil {
		panic(err)
	}
	r := gin.Default()
	app.LoadRoutes(r)
	if len(conf.HTTP.Port) != 0 {
		port = conf.HTTP.Port
	}
	err = r.Run(port)
	if err != nil {
		panic(err)
	}
}
