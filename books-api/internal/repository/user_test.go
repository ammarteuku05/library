package repository

import (
	"books-api/internal/entity"
	"books-api/shared"
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func SetupTestUser(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, *userImpl) {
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

func TestUserImpl_Create(t *testing.T) {
	tests := []struct {
		name        string
		user        *entity.User
		mockSetup   func(mock sqlmock.Sqlmock)
		expectError bool
	}{
		{
			name: "successful user creation",
			user: &entity.User{
				Id:        "123e4567-e89b-12d3-a456-426614174000",
				FullName:  "John Doe",
				Password:  "hashedpassword123",
				Email:     "john.doe@example.com",
				Role:      entity.UserType,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec("INSERT INTO (.+) VALUES (.+)").
					WithArgs(
						"123e4567-e89b-12d3-a456-426614174000",
						"John Doe",
						"hashedpassword123",
						"john.doe@example.com",
						"user",
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
					).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectError: false,
		},
		{
			name: "successful admin user creation",
			user: &entity.User{
				Id:        "123e4567-e89b-12d3-a456-426614174001",
				FullName:  "Admin User",
				Password:  "hashedadminpassword123",
				Email:     "admin@example.com",
				Role:      entity.AdminType,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec("INSERT INTO `users`").
					WithArgs(
						"123e4567-e89b-12d3-a456-426614174001",
						"Admin User",
						"hashedadminpassword123",
						"admin@example.com",
						"admin",
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
					).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectError: false,
		},
		{
			name: "database error during user creation",
			user: &entity.User{
				Id:        "123e4567-e89b-12d3-a456-426614174000",
				FullName:  "John Doe",
				Password:  "hashedpassword123",
				Email:     "john.doe@example.com",
				Role:      entity.UserType,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec("INSERT INTO (.+) VALUES (.+)").
					WithArgs(
						"123e4567-e89b-12d3-a456-426614174000",
						"John Doe",
						"hashedpassword123",
						"john.doe@example.com",
						"user",
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
					).
					WillReturnError(gorm.ErrInvalidDB)
				mock.ExpectRollback()
			},
			expectError: true,
		},
		{
			name: "duplicate email error",
			user: &entity.User{
				Id:        "123e4567-e89b-12d3-a456-426614174000",
				FullName:  "John Doe",
				Password:  "hashedpassword123",
				Email:     "existing@example.com",
				Role:      entity.UserType,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec("INSERT INTO (.+) VALUES (.+)").
					WithArgs(
						"123e4567-e89b-12d3-a456-426614174000",
						"John Doe",
						"hashedpassword123",
						"existing@example.com",
						"user",
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
					).
					WillReturnError(gorm.ErrDuplicatedKey)
				mock.ExpectRollback()
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, mock, repo := SetupTestUser(t)
			tt.mockSetup(mock)

			err := repo.Create(context.Background(), tt.user)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUserImpl_FindByID(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		mockSetup   func(mock sqlmock.Sqlmock)
		expectUser  *entity.User
		expectFound bool
		expectError bool
	}{
		{
			name: "successful find by id",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			mockSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "full_name", "password", "email", "role", "created_at", "updated_at",
				}).AddRow(
					"123e4567-e89b-12d3-a456-426614174000",
					"John Doe",
					"hashedpassword123",
					"john.doe@example.com",
					"user",
					time.Now(),
					time.Now(),
				)
				mock.ExpectQuery("SELECT").
					WithArgs("123e4567-e89b-12d3-a456-426614174000", 1).
					WillReturnRows(rows)
			},
			expectUser: &entity.User{
				Id:       "123e4567-e89b-12d3-a456-426614174000",
				FullName: "John Doe",
				Password: "hashedpassword123",
				Email:    "john.doe@example.com",
				Role:     entity.UserType,
			},
			expectFound: true,
			expectError: false,
		},
		{
			name: "user not found",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT").
					WithArgs("123e4567-e89b-12d3-a456-426614174000", 1).
					WillReturnError(gorm.ErrRecordNotFound)
			},
			expectUser:  nil,
			expectFound: false,
			expectError: false, // Note: FindByID returns found=false, error=nil for not found
		},
		{
			name: "database error",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT").
					WithArgs("123e4567-e89b-12d3-a456-426614174000", 1).
					WillReturnError(gorm.ErrInvalidDB)
			},
			expectUser:  nil,
			expectFound: false,
			expectError: true,
		},
		{
			name: "find admin user by id",
			id:   "123e4567-e89b-12d3-a456-426614174001",
			mockSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "full_name", "password", "email", "role", "created_at", "updated_at",
				}).AddRow(
					"123e4567-e89b-12d3-a456-426614174001",
					"Admin User",
					"hashedadminpassword123",
					"admin@example.com",
					"admin",
					time.Now(),
					time.Now(),
				)
				mock.ExpectQuery("SELECT").
					WithArgs("123e4567-e89b-12d3-a456-426614174001", 1).
					WillReturnRows(rows)
			},
			expectUser: &entity.User{
				Id:       "123e4567-e89b-12d3-a456-426614174001",
				FullName: "Admin User",
				Password: "hashedadminpassword123",
				Email:    "admin@example.com",
				Role:     entity.AdminType,
			},
			expectFound: true,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, mock, repo := SetupTestUser(t)
			tt.mockSetup(mock)

			user, found, err := repo.FindByID(context.Background(), tt.id)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.Equal(t, tt.expectFound, found)
			if tt.expectUser != nil {
				assert.Equal(t, tt.expectUser.Id, user.Id)
				assert.Equal(t, tt.expectUser.FullName, user.FullName)
				assert.Equal(t, tt.expectUser.Email, user.Email)
				assert.Equal(t, tt.expectUser.Role, user.Role)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUserImpl_UpdateByID(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		dataUpdate  map[string]interface{}
		mockSetup   func(mock sqlmock.Sqlmock)
		expectUser  *entity.User
		expectError bool
	}{
		{
			name: "successful update by id",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			dataUpdate: map[string]interface{}{
				"full_name": "Updated Name",
				"email":     "updated@example.com",
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				// Update query
				mock.ExpectBegin()
				mock.ExpectExec("UPDATE `users` SET").
					WithArgs(
						"updated@example.com",
						"Updated Name",
						sqlmock.AnyArg(), // updated_at
						"123e4567-e89b-12d3-a456-426614174000",
					).
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()

				// Find query to return updated user
				rows := sqlmock.NewRows([]string{
					"id", "full_name", "password", "email", "role", "created_at", "updated_at",
				}).AddRow(
					"123e4567-e89b-12d3-a456-426614174000",
					"Updated Name",
					"hashedpassword123",
					"updated@example.com",
					"user",
					time.Now(),
					time.Now(),
				)
				mock.ExpectQuery("SELECT").
					WithArgs("123e4567-e89b-12d3-a456-426614174000").
					WillReturnRows(rows)
			},
			expectUser: &entity.User{
				Id:       "123e4567-e89b-12d3-a456-426614174000",
				FullName: "Updated Name",
				Password: "hashedpassword123",
				Email:    "updated@example.com",
				Role:     entity.UserType,
			},
			expectError: false,
		},
		{
			name: "update password only",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			dataUpdate: map[string]interface{}{
				"password": "newhashedpassword123",
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				// Update query
				mock.ExpectBegin()
				mock.ExpectExec("UPDATE (.+)").
					WithArgs(
						"newhashedpassword123",
						sqlmock.AnyArg(), // updated_at
						"123e4567-e89b-12d3-a456-426614174000",
					).
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()

				// Find query to return updated user
				rows := sqlmock.NewRows([]string{
					"id", "full_name", "password", "email", "role", "created_at", "updated_at",
				}).AddRow(
					"123e4567-e89b-12d3-a456-426614174000",
					"John Doe",
					"newhashedpassword123",
					"john.doe@example.com",
					"user",
					time.Now(),
					time.Now(),
				)
				mock.ExpectQuery("SELECT").
					WithArgs("123e4567-e89b-12d3-a456-426614174000").
					WillReturnRows(rows)
			},
			expectUser: &entity.User{
				Id:       "123e4567-e89b-12d3-a456-426614174000",
				FullName: "John Doe",
				Password: "newhashedpassword123",
				Email:    "john.doe@example.com",
				Role:     entity.UserType,
			},
			expectError: false,
		},
		{
			name: "update error during update query",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			dataUpdate: map[string]interface{}{
				"full_name": "Updated Name",
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				// Update query error
				mock.ExpectBegin()
				mock.ExpectExec("UPDATE (.+)").
					WithArgs(
						"Updated Name",
						sqlmock.AnyArg(), // updated_at
						"123e4567-e89b-12d3-a456-426614174000",
					).
					WillReturnError(gorm.ErrInvalidDB)
				mock.ExpectRollback()
			},
			expectUser:  nil,
			expectError: true,
		},
		{
			name: "update error during find query",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			dataUpdate: map[string]interface{}{
				"full_name": "Updated Name",
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				// Update query success
				mock.ExpectBegin()
				mock.ExpectExec("UPDATE (.+)").
					WithArgs(
						"Updated Name",
						sqlmock.AnyArg(), // updated_at
						"123e4567-e89b-12d3-a456-426614174000",
					).
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()

				// Find query error
				mock.ExpectQuery("SELECT").
					WithArgs("123e4567-e89b-12d3-a456-426614174000").
					WillReturnError(gorm.ErrInvalidDB)
			},
			expectUser:  &entity.User{}, // GORM Find returns empty user on error, not nil
			expectError: true,
		},
		{
			name: "update with no matching records",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			dataUpdate: map[string]interface{}{
				"full_name": "Updated Name",
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				// Update query with no rows affected
				mock.ExpectBegin()
				mock.ExpectExec("UPDATE (.+)").
					WithArgs(
						"Updated Name",
						sqlmock.AnyArg(), // updated_at
						"123e4567-e89b-12d3-a456-426614174000",
					).
					WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectCommit()

				// Find query returns empty result
				rows := sqlmock.NewRows([]string{
					"id", "full_name", "password", "email", "role", "created_at", "updated_at",
				})
				mock.ExpectQuery("SELECT \\* FROM `users` WHERE id = \\?").
					WithArgs("123e4567-e89b-12d3-a456-426614174000").
					WillReturnRows(rows)
			},
			expectUser:  &entity.User{}, // GORM Find returns empty user when no records found
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, mock, repo := SetupTestUser(t)
			tt.mockSetup(mock)

			user, err := repo.UpdateByID(context.Background(), tt.id, tt.dataUpdate)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			if tt.expectUser != nil {
				assert.NotNil(t, user)
				assert.Equal(t, tt.expectUser.Id, user.Id)
				assert.Equal(t, tt.expectUser.FullName, user.FullName)
				assert.Equal(t, tt.expectUser.Email, user.Email)
				assert.Equal(t, tt.expectUser.Role, user.Role)
			} else {
				assert.Nil(t, user)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUserImpl_FindByEmail(t *testing.T) {
	tests := []struct {
		name        string
		email       string
		mockSetup   func(mock sqlmock.Sqlmock)
		expectUser  *entity.User
		expectError bool
	}{
		{
			name:  "successful find by email",
			email: "john.doe@example.com",
			mockSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "full_name", "password", "email", "role", "created_at", "updated_at",
				}).AddRow(
					"123e4567-e89b-12d3-a456-426614174000",
					"John Doe",
					"hashedpassword123",
					"john.doe@example.com",
					"user",
					time.Now(),
					time.Now(),
				)
				mock.ExpectQuery("SELECT").
					WithArgs("john.doe@example.com").
					WillReturnRows(rows)
			},
			expectUser: &entity.User{
				Id:       "123e4567-e89b-12d3-a456-426614174000",
				FullName: "John Doe",
				Password: "hashedpassword123",
				Email:    "john.doe@example.com",
				Role:     entity.UserType,
			},
			expectError: false,
		},
		{
			name:  "find admin user by email",
			email: "admin@example.com",
			mockSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "full_name", "password", "email", "role", "created_at", "updated_at",
				}).AddRow(
					"123e4567-e89b-12d3-a456-426614174001",
					"Admin User",
					"hashedadminpassword123",
					"admin@example.com",
					"admin",
					time.Now(),
					time.Now(),
				)
				mock.ExpectQuery("SELECT").
					WithArgs("admin@example.com").
					WillReturnRows(rows)
			},
			expectUser: &entity.User{
				Id:       "123e4567-e89b-12d3-a456-426614174001",
				FullName: "Admin User",
				Password: "hashedadminpassword123",
				Email:    "admin@example.com",
				Role:     entity.AdminType,
			},
			expectError: false,
		},
		{
			name:  "user not found by email",
			email: "nonexistent@example.com",
			mockSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "full_name", "password", "email", "role", "created_at", "updated_at",
				})
				mock.ExpectQuery("SELECT").
					WithArgs("nonexistent@example.com").
					WillReturnRows(rows)
			},
			expectUser:  &entity.User{}, // GORM Find returns empty user when no records found
			expectError: false,
		},
		{
			name:  "database error",
			email: "john.doe@example.com",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT \\* FROM `users` WHERE email = \\?").
					WithArgs("john.doe@example.com").
					WillReturnError(gorm.ErrInvalidDB)
			},
			expectUser:  &entity.User{}, // GORM Find returns empty user on error, not nil
			expectError: true,
		},
		{
			name:  "find user with special characters in email",
			email: "user+test@example-domain.co.uk",
			mockSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "full_name", "password", "email", "role", "created_at", "updated_at",
				}).AddRow(
					"123e4567-e89b-12d3-a456-426614174002",
					"Special User",
					"hashedpassword123",
					"user+test@example-domain.co.uk",
					"user",
					time.Now(),
					time.Now(),
				)
				mock.ExpectQuery("SELECT \\* FROM `users` WHERE email = \\?").
					WithArgs("user+test@example-domain.co.uk").
					WillReturnRows(rows)
			},
			expectUser: &entity.User{
				Id:       "123e4567-e89b-12d3-a456-426614174002",
				FullName: "Special User",
				Password: "hashedpassword123",
				Email:    "user+test@example-domain.co.uk",
				Role:     entity.UserType,
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, mock, repo := SetupTestUser(t)
			tt.mockSetup(mock)

			user, err := repo.FindByEmail(context.Background(), tt.email)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			if tt.expectUser != nil {
				assert.NotNil(t, user)
				assert.Equal(t, tt.expectUser.Id, user.Id)
				assert.Equal(t, tt.expectUser.FullName, user.FullName)
				assert.Equal(t, tt.expectUser.Email, user.Email)
				assert.Equal(t, tt.expectUser.Role, user.Role)
			} else {
				assert.Nil(t, user)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// Test helper function to create a sample user entity
func createSampleUser() *entity.User {
	return &entity.User{
		Id:        "123e4567-e89b-12d3-a456-426614174000",
		FullName:  "John Doe",
		Password:  "hashedpassword123",
		Email:     "john.doe@example.com",
		Role:      entity.UserType,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// Test helper function to create a sample admin user entity
func createSampleAdminUser() *entity.User {
	return &entity.User{
		Id:        "123e4567-e89b-12d3-a456-426614174001",
		FullName:  "Admin User",
		Password:  "hashedadminpassword123",
		Email:     "admin@example.com",
		Role:      entity.AdminType,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// Benchmark tests
func BenchmarkUserImpl_FindByID(b *testing.B) {
	_, mock, repo := SetupTestUser(&testing.T{})

	rows := sqlmock.NewRows([]string{
		"id", "full_name", "password", "email", "role", "created_at", "updated_at",
	}).AddRow(
		"123e4567-e89b-12d3-a456-426614174000",
		"John Doe",
		"hashedpassword123",
		"john.doe@example.com",
		"user",
		time.Now(),
		time.Now(),
	)

	mock.ExpectQuery("SELECT").
		WithArgs("123e4567-e89b-12d3-a456-426614174000", 1).
		WillReturnRows(rows)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = repo.FindByID(context.Background(), "123e4567-e89b-12d3-a456-426614174000")
	}
}

// Test edge cases and error scenarios
func TestUserImpl_EdgeCases(t *testing.T) {
	t.Run("create user with empty fields", func(t *testing.T) {
		_, mock, repo := SetupTestUser(t)

		user := &entity.User{
			Id:        "",
			FullName:  "",
			Password:  "",
			Email:     "",
			Role:      "",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		mock.ExpectBegin()
		mock.ExpectExec("INSERT INTO `users`").
			WithArgs(
				"",
				"",
				"",
				"",
				"",
				sqlmock.AnyArg(),
				sqlmock.AnyArg(),
			).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		err := repo.Create(context.Background(), user)
		assert.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("find by id with empty string", func(t *testing.T) {
		_, mock, repo := SetupTestUser(t)

		mock.ExpectQuery("SELECT").
			WithArgs("", 1).
			WillReturnError(gorm.ErrRecordNotFound)

		user, found, err := repo.FindByID(context.Background(), "")
		assert.NoError(t, err)
		assert.False(t, found)
		assert.Nil(t, user)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("update with empty data", func(t *testing.T) {
		_, mock, repo := SetupTestUser(t)

		dataUpdate := map[string]interface{}{}

		mock.ExpectBegin()
		mock.ExpectExec("UPDATE (.+)").
			WithArgs(
				sqlmock.AnyArg(), // updated_at
				"123e4567-e89b-12d3-a456-426614174000",
			).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		rows := sqlmock.NewRows([]string{
			"id", "full_name", "password", "email", "role", "created_at", "updated_at",
		}).AddRow(
			"123e4567-e89b-12d3-a456-426614174000",
			"John Doe",
			"hashedpassword123",
			"john.doe@example.com",
			"user",
			time.Now(),
			time.Now(),
		)
		mock.ExpectQuery("SELECT").
			WithArgs("123e4567-e89b-12d3-a456-426614174000").
			WillReturnRows(rows)

		user, err := repo.UpdateByID(context.Background(), "123e4567-e89b-12d3-a456-426614174000", dataUpdate)
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}
