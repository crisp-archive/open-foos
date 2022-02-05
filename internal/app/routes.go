package app

import (
	"github.com/gin-gonic/gin"
)

// LoadRoutes returns all routes
func (app *Application) LoadRoutes(r *gin.Engine) {
	r.GET("/", app.GinWrap(Index))
	r.GET("/index", app.GinWrap(Index))
	r.GET("/about", app.GinWrap(About))

	r.GET("/organizations", app.GinWrap(ListOrganization))
	org := r.Group("/organization")
	{
		org.POST("/", app.GinWrap(CreateOrganization))
		org.POST("/:id", app.GinWrap(UpdateOrganization))
		org.DELETE("/:id", app.GinWrap(DeleteOrganization))
	}

	r.GET("/events", app.GinWrap(ListEvent))
	trn := r.Group("/event")
	{
		trn.POST("/", app.GinWrap(CreateEvent))
		trn.POST("/:id", app.GinWrap(UpdateEvent))
		trn.DELETE("/:id", app.GinWrap(DeleteEvent))
		trn.POST("/:id/nextRound")
		trn.POST("/:id/finish")

		match := trn.Group("/match")
		match.POST("/:mid/submitResult")
		match.POST("/:mid/reset")
	}
}
