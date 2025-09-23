package di

import (
	"books-api/shared/config"

	"books-api/logger"
)

func NewLogger(config *config.Configuration) (logger.Logger, error) {
	return logger.New(&logger.Option{
		Level:      logger.Level(config.LogLevel),
		Formatter:  logger.Formatter(config.LogFormatter),
		MaxSize:    config.LogMaxSize,
		MaxBackups: config.LogMaxBackup,
		MaxAge:     config.LogMaxAge,
		Compress:   config.LogCompress,
	})
}
