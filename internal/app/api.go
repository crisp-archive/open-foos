package handler

import (
	"net/http"

	"github.com/crispgm/open-foos/internal/infra"
	"github.com/gin-gonic/gin"
	"github.com/go-kit/log"
)

// global logger
var glogger = util.NewLogger()

// LoadRoutes returns all routes
func LoadRoutes(r *gin.Engine) {
	r.GET("/", GinWrap(Index))
	r.GET("/index", GinWrap(Index))
	r.GET("/about", GinWrap(About))
}

// WebRequest .
type WebRequest struct {
	c      *gin.Context
	logger *log.Logger

	code     int
	Response WebResponse
}

// WebResponse .
type WebResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// WebHandler .
type WebHandler func(wr *WebRequest)

// GinWrap wrap a handler func to gin format
func GinWrap(wh WebHandler) gin.HandlerFunc {
	return func(c *gin.Context) {
		wr := &WebRequest{
			c:      c,
			logger: glogger,

			code: http.StatusOK,
			Response: WebResponse{
				Message: "success",
			},
		}
		wh(wr)
		c.JSON(wr.code, wr.Response)
	}
}
