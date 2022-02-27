package app

import "github.com/gin-contrib/sessions"

// User displays user info
func User(wr *WebRequest) {
	session := sessions.Default(wr.c)
	profile := session.Get("profile")
	wr.Response.Data = profile
}
