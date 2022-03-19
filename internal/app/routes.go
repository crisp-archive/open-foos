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
	event := r.Group("/event", auth.IsAuthenticated)
	{
		// Event info
		event.GET("/:id", app.GinWrap(GetEvent))
		event.POST("/", app.GinWrap(CreateEvent))
		event.POST("/:id", app.GinWrap(UpdateEvent))
		event.DELETE("/:id", app.GinWrap(DeleteEvent))
		// Event Players
		event.POST("/:id/player/:pid", app.GinWrap(CreateEventPlayer))
		event.POST("/:id/player/:pid/activate", app.GinWrap(ActivateEventPlayer))
		event.POST("/:id/player/:pid/deactivate", app.GinWrap(DeactivateEventPlayer))
		event.DELETE("/:id/player/:pid", app.GinWrap(DeleteEventPlayer))
		// Rounds
		event.POST("/:id/nextRound", app.GinWrap(NextRound))
		event.POST("/:id/finish", app.GinWrap(FinishEvent))
		// Matches
		match := event.Group("/matches")
		match.POST("/:mid/submitResult")
		match.POST("/:mid/reset")
	}
}
