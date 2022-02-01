package main

import (
	"flag"

	"github.com/crispgm/open-foos/internal/app"
	"github.com/gin-gonic/gin"
)

var port string

func main() {
	flag.StringVar(&port, "port", ":80", "Port")
	flag.Parse()

	r := gin.Default()
	app.LoadRoutes(r)
	err := r.Run(port)
	if err != nil {
		panic(err)
	}
}
