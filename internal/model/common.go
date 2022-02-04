package model

// SessionUser .
type SessionUser struct {
	ID       uint
	Name     string
	Email    string
	Portrait string
}

// Pagination .
type Pagination struct {
	Total     int64 `json:"total"`
	PageSize  int   `json:"pageSize"`
	StartFrom uint  `json:"startFrom"`
	NextFrom  uint  `json:"nextFrom"`
}
