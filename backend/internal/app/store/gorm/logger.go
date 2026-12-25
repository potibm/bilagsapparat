package gorm

import (
	"log"
	"os"
	"time"

	"gorm.io/gorm/logger"
)

const slowQueryThreshold = 200 * time.Millisecond

// newGormLogger logs slow queries and real errors only. "Record not found" is a normal answer to lookups such
// as "does this key exist yet?" (importers, upserts) and must not show up as an error.
func newGormLogger() logger.Interface {
	return logger.New(log.New(os.Stderr, "\n", log.LstdFlags), logger.Config{
		SlowThreshold:             slowQueryThreshold,
		LogLevel:                  logger.Warn,
		IgnoreRecordNotFoundError: true,
		Colorful:                  false,
	})
}
