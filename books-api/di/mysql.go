package di

import (
	"books-api/shared/config"
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type (
	MysqlOption struct {
		ConnectionString                     string
		MaxLifeTimeConnection                time.Duration
		MaxIdleConnection, MaxOpenConnection int
	}
)

func NewMysql(option *MysqlOption) (*gorm.DB, error) {
	var (
		opts = &gorm.Config{
			Logger: logger.New(
				log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
				logger.Config{
					SlowThreshold:             time.Second, // Slow SQL threshold
					LogLevel:                  logger.Info, // Log level
					IgnoreRecordNotFoundError: true,        // Ignore ErrRecordNotFound error for logger
					ParameterizedQueries:      false,       // Include parameters in queries
					Colorful:                  true,        // Enable color for better readability
				},
			),
		}
	)

	db, err := gorm.Open(mysql.Open(option.ConnectionString), opts)
	if err != nil {
		return nil, err
	}

	sql, err := db.DB()

	if err != nil {
		return nil, err
	}

	sql.SetConnMaxLifetime(option.MaxLifeTimeConnection)
	sql.SetMaxOpenConns(option.MaxOpenConnection)
	sql.SetMaxIdleConns(option.MaxIdleConnection)

	return db, nil
}

func NewOrm(config *config.Configuration) (*gorm.DB, error) {
	duration, err := time.ParseDuration(config.DbMaxLifeTimeConnection)

	if err != nil {
		return nil, err
	}

	// Build MySQL connection string with required parameters
	connectionString := fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		config.DbUser,
		config.DbPass,
		config.DbHost,
		config.DbPort,
		config.DbName,
	)
	// Configure MySQL connection options
	mysqlOptions := &MysqlOption{
		ConnectionString:      connectionString,
		MaxOpenConnection:     config.DbMaxOpenConnection,
		MaxIdleConnection:     config.DbMaxIdleConnection,
		MaxLifeTimeConnection: duration,
	}

	return NewMysql(mysqlOptions)
}
