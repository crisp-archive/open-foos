package api

import (
	"net/http"

	"github.com/crispgm/open-foos/internal/app"
	"github.com/gin-gonic/gin"
)

// Handler Vercel faas function
func Handler(w http.ResponseWriter, r *http.Request) {
	var appl app.Application
	var err error
	err = appl.Init("../conf/prod.yaml")
	if err != nil {
		panic(err)
	}
	router := gin.Default()
	gin.SetMode(gin.ReleaseMode)
	appl.LoadRoutes(router)
	router.ServeHTTP(w, r)
}
