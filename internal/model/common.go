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
	Total     int64
	PageSize  int
	StartFrom uint
	NextFrom  uint
}
