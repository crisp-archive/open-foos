package infra

import (
	"os"

	"github.com/go-kit/log"
)

// NewLogger .
func NewLogger() *log.Logger {
	w := log.NewSyncWriter(os.Stderr)
	logger := log.NewLogfmtLogger(w)
	return &logger
}
