package infra

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadDB(t *testing.T) {
	db, err := LoadDB(DBConf{
		Provider: "mysql",
		Host:     "127.0.0.1:3306",
		Name:     "open_foos_dev",
		User:     "root",
		Pass:     "123",
	})
	if assert.NoError(t, err) {
		assert.NotNil(t, db)
	}
}
