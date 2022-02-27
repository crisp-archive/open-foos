package app

import (
	"encoding/gob"

	"github.com/crispgm/open-foos/internal/auth"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

// LoadRoutes returns all routes
func (app *Application) LoadRoutes(r *gin.Engine) {
	// auth
	gob.Register(map[string]interface{}{})
	store := cookie.NewStore([]byte("secret"))
	r.Use(sessions.Sessions("auth-session", store))
	authenticator, err := auth.New(app.conf.Auth0)
	if err != nil {
		panic(err)
	}
	r.GET("/login", Login(authenticator))
	r.GET("/callback", Callback(authenticator))
	r.GET("/logout", Logout)
	r.GET("/user", app.GinWrap(User))

	// pages
	r.GET("/", app.GinWrap(Index))
	r.GET("/index", app.GinWrap(Index))
	r.GET("/about", app.GinWrap(About))

	r.GET("/organizations", auth.IsAuthenticated, app.GinWrap(ListOrganization))
	org := r.Group("/organization", auth.IsAuthenticated)
	{
		org.POST("/", app.GinWrap(CreateOrganization))
		org.POST("/:id", app.GinWrap(UpdateOrganization))
		org.DELETE("/:id", app.GinWrap(DeleteOrganization))
	}

	r.GET("/players", auth.IsAuthenticated, app.GinWrap(ListPlayer))
	player := r.Group("/player", auth.IsAuthenticated)
	{
		player.POST("/", app.GinWrap(CreatePlayer))
		player.POST("/:id", app.GinWrap(UpdatePlayer))
		player.DELETE("/:id", app.GinWrap(DeletePlayer))
	}

	r.GET("/events", auth.IsAuthenticated, app.GinWrap(ListEvent))
	trn := r.Group("/event", auth.IsAuthenticated)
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
