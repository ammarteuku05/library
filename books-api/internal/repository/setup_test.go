package repository

import (
	"books-api/shared"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func SetupTestBooks(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, *bookImpl) {
	// Create sqlmock database connection
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	// Wrap sqlmock DB into gorm.DB
	dialector := mysql.New(mysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true, // skips version check
	})
	gormDB, err := gorm.Open(dialector, &gorm.Config{})
	require.NoError(t, err)

	// Build repo with gorm
	repo := &bookImpl{shared.Deps{
		DB: gormDB,
	}}

	return gormDB, mock, repo
}

func SetupTestUsers(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, *userImpl) {
	// Create sqlmock database connection
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	// Wrap sqlmock DB into gorm.DB
	dialector := mysql.New(mysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true, // skips version check
	})
	gormDB, err := gorm.Open(dialector, &gorm.Config{})
	require.NoError(t, err)

	// Build repo with gorm
	repo := &userImpl{shared.Deps{
		DB: gormDB,
	}}

	return gormDB, mock, repo
}
