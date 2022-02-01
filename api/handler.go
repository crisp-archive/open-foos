package main

import (
	"net/http"

	"github.com/crispgm/open-foos/internal/app"
	"github.com/gin-gonic/gin"
)

// Handler Vercel faas function
func Handler(w http.ResponseWriter, r *http.Request) {
	router := gin.Default()
	app.LoadRoutes(router)
	router.ServeHTTP(w, r)
}
