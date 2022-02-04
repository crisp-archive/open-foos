package model

// Pagination .
type Pagination struct {
	Total     int64
	PageSize  int
	StartFrom uint
	NextFrom  uint
}
