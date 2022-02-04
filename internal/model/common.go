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

type PaginationParams struct {
	StartFrom uint `binding:"gte=0" form:"startFrom"`
	PageSize  int  `binding:"required,oneof=10 20 50" form:"pageSize"`
}
