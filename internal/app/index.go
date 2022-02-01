package app

// Index .
func Index(wr *WebRequest) {
	wr.Response.Data = "hello world"
}

// About .
func About(wr *WebRequest) {
	wr.Response.Data = "hello world"
}
