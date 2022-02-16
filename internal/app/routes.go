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

	r.GET("/players", app.GinWrap(ListPlayer))
	player := r.Group("/player")
	{
		player.POST("/", app.GinWrap(CreatePlayer))
		player.POST("/:id", app.GinWrap(UpdatePlayer))
		player.DELETE("/:id", app.GinWrap(DeletePlayer))
	}

	r.GET("/events", app.GinWrap(ListEvent))
	trn := r.Group("/event")
	{
		trn.POST("/", app.GinWrap(CreateEvent))
		trn.POST("/:id", app.GinWrap(UpdateEvent))
		trn.DELETE("/:id", app.GinWrap(DeleteEvent))
		trn.GET("/:id")
		trn.POST("/:id/nextRound")
		trn.POST("/:id/finish")

		match := trn.Group("/match")
		match.POST("/:mid/submitResult")
		match.POST("/:mid/reset")
		match.POST("/:mid/cancel")

		user := trn.Group("/user")
		user.POST("/:uid/activate")
		user.POST("/:uid/deactivate")
	}
}
