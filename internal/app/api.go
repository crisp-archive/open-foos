package app

import (
	"net/http"
	"os"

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
	app.conf, err = infra.LoadConf("./")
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

// WebRequest .
type WebRequest struct {
	c      *gin.Context
	logger *log.Logger
	db     *gorm.DB
	user   *model.SessionUser

	code     int
	Response WebResponse
}

// WebResponse .
type WebResponse struct {
	Message    string            `json:"message,omitempty"`
	Data       interface{}       `json:"data,omitempty"`
	Pagination *model.Pagination `json:"pagination,omitempty"`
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
			user: &model.SessionUser{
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
