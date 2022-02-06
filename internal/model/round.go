package model

import "gorm.io/gorm"

// Round .
type Round struct {
	gorm.Model

	Name    string
	Matches []Match
}
