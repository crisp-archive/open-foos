package app

import (
	"net/http"

	"github.com/crispgm/open-foos/internal/infra"
	"github.com/crispgm/open-foos/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/go-kit/log"
	"gorm.io/gorm"
)

// Application globals
type Application struct {
	path string

	logger *log.Logger
	conf   *infra.Conf
	db     *gorm.DB
}

// Init globals
func (app *Application) Init(confPath string) error {
	var err error
	app.path = confPath
	app.logger = infra.NewLogger()
	app.conf, err = infra.LoadConf(confPath)
	if err != nil {
		return err
	}
	app.db, err = infra.LoadDB(app.conf.DB)
	if err != nil {
		return err
	}

	return nil
}

// Conf getter
func (app Application) Conf() infra.Conf {
	return *app.conf
}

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

	r.GET("/tournaments")
	trn := r.Group("/tournament")
	{
		trn.POST("/")
		trn.POST("/:id")
		trn.DELETE("/:id")
		trn.POST("/:id/nextRound")
		trn.POST("/:id/finish")

		match := trn.Group("/match")
		match.POST("/:mid/submitResult")
		match.POST("/:mid/reset")
	}
}

// SessionUser .
type SessionUser struct {
	ID       uint
	Name     string
	Email    string
	Portrait string
}

// WebRequest .
type WebRequest struct {
	c      *gin.Context
	logger *log.Logger
	db     *gorm.DB
	user   *SessionUser

	code     int
	Response WebResponse
}

// WebResponse .
type WebResponse struct {
	Message    string            `json:"Message,omitempty"`
	Data       interface{}       `json:"Data,omitempty"`
	Pagination *model.Pagination `json:"Pagination,omitempty"`
}

// WebHandler .
type WebHandler func(wr *WebRequest)

// GinWrap wrap a handler func to gin format
func (app *Application) GinWrap(wh WebHandler) gin.HandlerFunc {
	return func(c *gin.Context) {
		wr := &WebRequest{
			c:      c,
			db:     app.db,
			logger: app.logger,
			user: &SessionUser{
				ID:   123,
				Name: "test",
			},

			code: http.StatusOK,
			Response: WebResponse{
				Message: "success",
			},
		}
		wh(wr)
		c.JSON(wr.code, wr.Response)
	}
}
