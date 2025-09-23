package repository

import (
	"books-api/internal/entity"
	"books-api/shared/dto"
	"books-api/shared/errors"
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestBookImpl_Insert(t *testing.T) {
	tests := []struct {
		name        string
		book        entity.Books
		mockSetup   func(mock sqlmock.Sqlmock)
		expectError bool
	}{
		{
			name: "successful insert",
			book: entity.Books{
				ID:                "123e4567-e89b-12d3-a456-426614174000",
				Status:            entity.StatusBookActive,
				Title:             "Test Book",
				YearOfPublication: 2023,
				ISBN:              "9781234567890",
				Description:       "Test description",
				Genre:             "Fiction",
				Pages:             200,
				Language:          "English",
				Publisher:         "Test Publisher",
				Amount:            5,
				CreatedAt:         time.Now(),
				UpdatedAt:         time.Now(),
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec("INSERT INTO `books`").
					WithArgs(
						"123e4567-e89b-12d3-a456-426614174000",
						"active",
						"Test Book",
						2023,
						"9781234567890",
						"Test description",
						"Fiction",
						200,
						"English",
						"Test Publisher",
						5,
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						nil,
					).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectError: false,
		},
		{
			name: "database error during insert",
			book: entity.Books{
				ID:                "123e4567-e89b-12d3-a456-426614174000",
				Status:            entity.StatusBookActive,
				Title:             "Test Book",
				YearOfPublication: 2023,
				ISBN:              "9781234567890",
				Description:       "Test description",
				Genre:             "Fiction",
				Pages:             200,
				Language:          "English",
				Publisher:         "Test Publisher",
				Amount:            5,
				CreatedAt:         time.Now(),
				UpdatedAt:         time.Now(),
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec("INSERT INTO `books`").
					WithArgs(
						"123e4567-e89b-12d3-a456-426614174000",
						"active",
						"Test Book",
						2023,
						"9781234567890",
						"Test description",
						"Fiction",
						200,
						"English",
						"Test Publisher",
						5,
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						nil,
					).
					WillReturnError(gorm.ErrInvalidDB)
				mock.ExpectRollback()
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, mock, repo := SetupTestBooks(t)
			tt.mockSetup(mock)

			err := repo.Insert(context.Background(), tt.book)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestBookImpl_GetById(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		mockSetup   func(mock sqlmock.Sqlmock)
		expectBook  *entity.Books
		expectFound bool
		expectError bool
	}{
		{
			name: "successful get by id",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			mockSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "status", "title", "year_of_publication", "isbn",
					"description", "genre", "pages", "language", "publisher",
					"amount", "created_at", "updated_at", "deleted_at",
				}).AddRow(
					"123e4567-e89b-12d3-a456-426614174000",
					"active",
					"Test Book",
					2023,
					"9781234567890",
					"Test description",
					"Fiction",
					200,
					"English",
					"Test Publisher",
					5,
					time.Now(),
					time.Now(),
					nil,
				)
				mock.ExpectQuery("SELECT").
					WithArgs("123e4567-e89b-12d3-a456-426614174000", 1).
					WillReturnRows(rows)
			},
			expectBook: &entity.Books{
				ID:                "123e4567-e89b-12d3-a456-426614174000",
				Status:            "active",
				Title:             "Test Book",
				YearOfPublication: 2023,
				ISBN:              "9781234567890",
				Description:       "Test description",
				Genre:             "Fiction",
				Pages:             200,
				Language:          "English",
				Publisher:         "Test Publisher",
				Amount:            5,
			},
			expectFound: true,
			expectError: false,
		},
		{
			name: "book not found",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT").
					WithArgs("123e4567-e89b-12d3-a456-426614174000", 1).
					WillReturnError(gorm.ErrRecordNotFound)
			},
			expectBook:  nil,
			expectFound: false,
			expectError: true,
		},
		{
			name: "database error",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT").
					WithArgs("123e4567-e89b-12d3-a456-426614174000", 1).
					WillReturnError(gorm.ErrInvalidDB)
			},
			expectBook:  nil,
			expectFound: false,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, mock, repo := SetupTestBooks(t)
			tt.mockSetup(mock)

			book, found, err := repo.GetById(context.Background(), tt.id)

			if tt.expectError {
				if tt.name == "book not found" {
					assert.Error(t, err)
					assert.Equal(t, errors.ErrRecordNotFound, err)
				} else {
					assert.Error(t, err)
				}
			} else {
				assert.NoError(t, err)
			}

			assert.Equal(t, tt.expectFound, found)
			if tt.expectBook != nil {
				assert.Equal(t, tt.expectBook.ID, book.ID)
				assert.Equal(t, tt.expectBook.Title, book.Title)
				assert.Equal(t, tt.expectBook.ISBN, book.ISBN)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestBookImpl_GetByISBN(t *testing.T) {
	tests := []struct {
		name        string
		isbn        string
		mockSetup   func(mock sqlmock.Sqlmock)
		expectBook  *entity.Books
		expectFound bool
		expectError bool
	}{
		{
			name: "successful get by isbn",
			isbn: "9781234567890",
			mockSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "status", "title", "year_of_publication", "isbn",
					"description", "genre", "pages", "language", "publisher",
					"amount", "created_at", "updated_at", "deleted_at",
				}).AddRow(
					"123e4567-e89b-12d3-a456-426614174000",
					"active",
					"Test Book",
					2023,
					"9781234567890",
					"Test description",
					"Fiction",
					200,
					"English",
					"Test Publisher",
					5,
					time.Now(),
					time.Now(),
					nil,
				)
				mock.ExpectQuery("SELECT").
					WithArgs("9781234567890", 1).
					WillReturnRows(rows)
			},
			expectBook: &entity.Books{
				ID:                "123e4567-e89b-12d3-a456-426614174000",
				Status:            "active",
				Title:             "Test Book",
				YearOfPublication: 2023,
				ISBN:              "9781234567890",
				Description:       "Test description",
				Genre:             "Fiction",
				Pages:             200,
				Language:          "English",
				Publisher:         "Test Publisher",
				Amount:            5,
			},
			expectFound: true,
			expectError: false,
		},
		{
			name: "book not found by isbn",
			isbn: "9781234567890",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT").
					WithArgs("9781234567890", 1).
					WillReturnError(gorm.ErrRecordNotFound)
			},
			expectBook:  nil,
			expectFound: false,
			expectError: true,
		},
		{
			name: "database error",
			isbn: "9781234567890",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT").
					WithArgs("9781234567890", 1).
					WillReturnError(gorm.ErrInvalidDB)
			},
			expectBook:  nil,
			expectFound: false,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, mock, repo := SetupTestBooks(t)
			tt.mockSetup(mock)

			book, found, err := repo.GetByISBN(context.Background(), tt.isbn)

			if tt.expectError {
				if tt.name == "book not found by isbn" {
					assert.Error(t, err)
					assert.Equal(t, errors.ErrRecordNotFound, err)
				} else {
					assert.Error(t, err)
				}
			} else {
				assert.NoError(t, err)
			}

			assert.Equal(t, tt.expectFound, found)
			if tt.expectBook != nil {
				assert.Equal(t, tt.expectBook.ID, book.ID)
				assert.Equal(t, tt.expectBook.Title, book.Title)
				assert.Equal(t, tt.expectBook.ISBN, book.ISBN)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestBookImpl_GetAll(t *testing.T) {
	tests := []struct {
		name        string
		query       *dto.QueryFilterGetBooks
		mockSetup   func(mock sqlmock.Sqlmock)
		expectCount int
		expectError bool
	}{
		{
			name: "successful get all without filters",
			query: &dto.QueryFilterGetBooks{
				Page:    1,
				PerPage: 1,
				Sort:    "DESC",
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				// Count query
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(2)
				mock.ExpectQuery("SELECT").
					WithArgs("active").
					WillReturnRows(countRows)

				// Select query
				rows := sqlmock.NewRows([]string{
					"id", "status", "title", "year_of_publication", "isbn",
					"description", "genre", "pages", "language", "publisher",
					"amount", "created_at", "updated_at", "deleted_at",
				}).AddRow(
					"123e4567-e89b-12d3-a456-426614174000",
					"active",
					"Test Book 1",
					2023,
					"9781234567890",
					"Test description 1",
					"Fiction",
					200,
					"English",
					"Test Publisher",
					5,
					time.Now(),
					time.Now(),
					nil,
				).AddRow(
					"123e4567-e89b-12d3-a456-426614174001",
					"active",
					"Test Book 2",
					2022,
					"9781234567891",
					"Test description 2",
					"Non-Fiction",
					300,
					"English",
					"Test Publisher 2",
					3,
					time.Now(),
					time.Now(),
					nil,
				)
				mock.ExpectQuery("SELECT").
					WithArgs("active", 1, 1).
					WillReturnRows(rows)
			},
			expectCount: 2,
			expectError: false,
		},
		{
			name: "successful get all with title filter",
			query: &dto.QueryFilterGetBooks{
				Title:   "Test",
				Page:    1,
				PerPage: 1,
				Sort:    "ASC",
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				// Count query
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(1)
				mock.ExpectQuery("SELECT").
					WithArgs("active", "%Test%").
					WillReturnRows(countRows)

				// Select query
				rows := sqlmock.NewRows([]string{
					"id", "status", "title", "year_of_publication", "isbn",
					"description", "genre", "pages", "language", "publisher",
					"amount", "created_at", "updated_at", "deleted_at",
				}).AddRow(
					"123e4567-e89b-12d3-a456-426614174000",
					"active",
					"Test Book",
					2023,
					"9781234567890",
					"Test description",
					"Fiction",
					200,
					"English",
					"Test Publisher",
					5,
					time.Now(),
					time.Now(),
					nil,
				)
				mock.ExpectQuery("SELECT").
					WithArgs("active", "%Test%", 1, 1).
					WillReturnRows(rows)
			},
			expectCount: 1,
			expectError: false,
		},
		{
			name: "successful get all with multiple filters",
			query: &dto.QueryFilterGetBooks{
				Title:    "Test",
				Genre:    "Fiction",
				Language: "English",
				Page:     10,
				PerPage:  10,
				Sort:     "DESC",
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				// Count query
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(1)
				mock.ExpectQuery("SELECT").
					WithArgs("active", "%Test%", "%Fiction%", "%English%").
					WillReturnRows(countRows)

				// Select query
				rows := sqlmock.NewRows([]string{
					"id", "status", "title", "year_of_publication", "isbn",
					"description", "genre", "pages", "language", "publisher",
					"amount", "created_at", "updated_at", "deleted_at",
				}).AddRow(
					"123e4567-e89b-12d3-a456-426614174000",
					"active",
					"Test Book",
					2023,
					"9781234567890",
					"Test description",
					"Fiction",
					200,
					"English",
					"Test Publisher",
					5,
					time.Now(),
					time.Now(),
					nil,
				)
				mock.ExpectQuery("SELECT").
					WithArgs("active", "%Test%", "%Fiction%", "%English%", 10, 10).
					WillReturnRows(rows)
			},
			expectCount: 1,
			expectError: false,
		},
		{
			name: "count query error",
			query: &dto.QueryFilterGetBooks{
				Page:    10,
				PerPage: 10,
				Sort:    "DESC",
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT").
					WithArgs("active").
					WillReturnError(gorm.ErrInvalidDB)
			},
			expectCount: 0,
			expectError: true,
		},
		{
			name: "select query error",
			query: &dto.QueryFilterGetBooks{
				Page:    1,
				PerPage: 1,
				Sort:    "DESC",
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				// Count query
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(2)
				mock.ExpectQuery("SELECT").
					WithArgs("active").
					WillReturnRows(countRows)

				// Select query error
				mock.ExpectQuery("SELECT").
					WithArgs("active", 1, 1).
					WillReturnError(gorm.ErrInvalidDB)
			},
			expectCount: 0,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, mock, repo := SetupTestBooks(t)
			tt.mockSetup(mock)

			books, count, err := repo.GetAll(context.Background(), tt.query)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, books)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, books)
				assert.Equal(t, tt.expectCount, count)
				assert.Equal(t, tt.expectCount, len(*books))
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestBookImpl_Updates(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		mapUpdate   map[string]interface{}
		mockSetup   func(mock sqlmock.Sqlmock)
		expectError bool
	}{
		{
			name: "successful update",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			mapUpdate: map[string]interface{}{
				"title":       "Updated Title",
				"description": "Updated description",
				"amount":      10,
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec("UPDATE `books` SET").
					WithArgs(
						10,
						"Updated description",
						"Updated Title",
						sqlmock.AnyArg(), // updated_at
						"123e4567-e89b-12d3-a456-426614174000",
						"active",
					).
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			},
			expectError: false,
		},
		{
			name: "update with no matching records",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			mapUpdate: map[string]interface{}{
				"title": "Updated Title",
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec("UPDATE `books` SET").
					WithArgs(
						"Updated Title",
						sqlmock.AnyArg(), // updated_at
						"123e4567-e89b-12d3-a456-426614174000",
						"active",
					).
					WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectCommit()
			},
			expectError: false,
		},
		{
			name: "database error during update",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			mapUpdate: map[string]interface{}{
				"title": "Updated Title",
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec("UPDATE (.+)").
					WithArgs(
						"Updated Title",
						sqlmock.AnyArg(), // updated_at
						"123e4567-e89b-12d3-a456-426614174000",
						"active",
					).
					WillReturnError(gorm.ErrInvalidDB)
				mock.ExpectRollback()
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, mock, repo := SetupTestBooks(t)
			tt.mockSetup(mock)

			err := repo.Updates(context.Background(), tt.id, tt.mapUpdate)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// Benchmark tests
func BenchmarkBookImpl_GetById(b *testing.B) {
	b.ReportAllocs()

	_, mock, repo := SetupTestBooks(&testing.T{})
	defer func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			b.Errorf("mock expectations were not met: %v", err)
		}
	}()

	rows := sqlmock.NewRows([]string{
		"id", "status", "title", "year_of_publication", "isbn",
		"description", "genre", "pages", "language", "publisher",
		"amount", "created_at", "updated_at", "deleted_at",
	}).AddRow(
		"123e4567-e89b-12d3-a456-426614174000",
		"active",
		"Test Book",
		2023,
		"9781234567890",
		"Test description",
		"Fiction",
		200,
		"English",
		"Test Publisher",
		5,
		time.Now(),
		time.Now(),
		nil,
	)

	// Setup mock expectations for all iterations
	for i := 0; i < b.N; i++ {
		mock.ExpectQuery("SELECT").
			WithArgs("123e4567-e89b-12d3-a456-426614174000", 1).
			WillReturnRows(rows)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = repo.GetById(context.Background(), "123e4567-e89b-12d3-a456-426614174000")
	}
}

func BenchmarkBookImpl_GetByISBN(b *testing.B) {
	b.ReportAllocs()

	_, mock, repo := SetupTestBooks(&testing.T{})
	defer func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			b.Errorf("mock expectations were not met: %v", err)
		}
	}()

	rows := sqlmock.NewRows([]string{
		"id", "status", "title", "year_of_publication", "isbn",
		"description", "genre", "pages", "language", "publisher",
		"amount", "created_at", "updated_at", "deleted_at",
	}).AddRow(
		"123e4567-e89b-12d3-a456-426614174000",
		"active",
		"Test Book",
		2023,
		"9781234567890",
		"Test description",
		"Fiction",
		200,
		"English",
		"Test Publisher",
		5,
		time.Now(),
		time.Now(),
		nil,
	)

	// Setup mock expectations for all iterations
	for i := 0; i < b.N; i++ {
		mock.ExpectQuery("SELECT").
			WithArgs("9781234567890", 1).
			WillReturnRows(rows)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = repo.GetByISBN(context.Background(), "9781234567890")
	}
}

func BenchmarkBookImpl_Insert(b *testing.B) {
	b.ReportAllocs()

	_, mock, repo := SetupTestBooks(&testing.T{})
	defer func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			b.Errorf("mock expectations were not met: %v", err)
		}
	}()

	book := entity.Books{
		ID:                "123e4567-e89b-12d3-a456-426614174000",
		Status:            entity.StatusBookActive,
		Title:             "Test Book",
		YearOfPublication: 2023,
		ISBN:              "9781234567890",
		Description:       "Test description",
		Genre:             "Fiction",
		Pages:             200,
		Language:          "English",
		Publisher:         "Test Publisher",
		Amount:            5,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	// Setup mock expectations for all iterations
	for i := 0; i < b.N; i++ {
		mock.ExpectBegin()
		mock.ExpectExec("INSERT INTO `books`").
			WithArgs(
				"123e4567-e89b-12d3-a456-426614174000",
				"active",
				"Test Book",
				2023,
				"9781234567890",
				"Test description",
				"Fiction",
				200,
				"English",
				"Test Publisher",
				5,
				sqlmock.AnyArg(),
				sqlmock.AnyArg(),
				nil,
			).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = repo.Insert(context.Background(), book)
	}
}

func BenchmarkBookImpl_Updates(b *testing.B) {
	b.ReportAllocs()

	_, mock, repo := SetupTestBooks(&testing.T{})
	defer func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			b.Errorf("mock expectations were not met: %v", err)
		}
	}()

	mapUpdate := map[string]interface{}{
		"title":       "Updated Title",
		"description": "Updated description",
		"amount":      10,
	}

	// Setup mock expectations for all iterations
	for i := 0; i < b.N; i++ {
		mock.ExpectBegin()
		mock.ExpectExec("UPDATE `books` SET").
			WithArgs(
				10,
				"Updated description",
				"Updated Title",
				sqlmock.AnyArg(), // updated_at
				"123e4567-e89b-12d3-a456-426614174000",
				"active",
			).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = repo.Updates(context.Background(), "123e4567-e89b-12d3-a456-426614174000", mapUpdate)
	}
}

func BenchmarkBookImpl_GetAll_NoFilters(b *testing.B) {
	b.ReportAllocs()

	_, mock, repo := SetupTestBooks(&testing.T{})

	query := &dto.QueryFilterGetBooks{
		Page:    1,
		PerPage: 10,
		Sort:    "DESC",
	}

	// Setup mock expectations for all iterations
	for i := 0; i < b.N; i++ {
		// Count query
		countRows := sqlmock.NewRows([]string{"count"}).AddRow(100)
		mock.ExpectQuery("SELECT").
			WithArgs("active").
			WillReturnRows(countRows)

		// Select query
		rows := sqlmock.NewRows([]string{
			"id", "status", "title", "year_of_publication", "isbn",
			"description", "genre", "pages", "language", "publisher",
			"amount", "created_at", "updated_at", "deleted_at",
		})
		for j := 0; j < 10; j++ {
			rows.AddRow(
				"123e4567-e89b-12d3-a456-42661417400"+fmt.Sprintf("%d", j),
				"active",
				"Test Book "+fmt.Sprintf("%d", j),
				2023,
				"978123456789"+fmt.Sprintf("%d", j),
				"Test description",
				"Fiction",
				200,
				"English",
				"Test Publisher",
				5,
				time.Now(),
				time.Now(),
				nil,
			)
		}
		mock.ExpectQuery("SELECT").
			WithArgs("active", 1, 10).
			WillReturnRows(rows)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = repo.GetAll(context.Background(), query)
	}
}

func BenchmarkBookImpl_GetAll_WithFilters(b *testing.B) {
	b.ReportAllocs()

	_, mock, repo := SetupTestBooks(&testing.T{})

	query := &dto.QueryFilterGetBooks{
		Title:    "Test",
		Genre:    "Fiction",
		Language: "English",
		Page:     1,
		PerPage:  10,
		Sort:     "ASC",
	}

	// Setup mock expectations for all iterations
	for i := 0; i < b.N; i++ {
		// Count query
		countRows := sqlmock.NewRows([]string{"count"}).AddRow(50)
		mock.ExpectQuery("SELECT").
			WithArgs("active", "%Test%", "%Fiction%", "%English%").
			WillReturnRows(countRows)

		// Select query
		rows := sqlmock.NewRows([]string{
			"id", "status", "title", "year_of_publication", "isbn",
			"description", "genre", "pages", "language", "publisher",
			"amount", "created_at", "updated_at", "deleted_at",
		})
		for j := 0; j < 10; j++ {
			rows.AddRow(
				"123e4567-e89b-12d3-a456-42661417400"+fmt.Sprintf("%d", j),
				"active",
				"Test Book "+fmt.Sprintf("%d", j),
				2023,
				"978123456789"+fmt.Sprintf("%d", j),
				"Test description",
				"Fiction",
				200,
				"English",
				"Test Publisher",
				5,
				time.Now(),
				time.Now(),
				nil,
			)
		}
		mock.ExpectQuery("SELECT").
			WithArgs("active", "%Test%", "%Fiction%", "%English%", 1, 10).
			WillReturnRows(rows)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = repo.GetAll(context.Background(), query)
	}
}

// Parallel benchmark tests
func BenchmarkBookImpl_GetById_Parallel(b *testing.B) {
	b.ReportAllocs()

	_, mock, repo := SetupTestBooks(&testing.T{})

	rows := sqlmock.NewRows([]string{
		"id", "status", "title", "year_of_publication", "isbn",
		"description", "genre", "pages", "language", "publisher",
		"amount", "created_at", "updated_at", "deleted_at",
	}).AddRow(
		"123e4567-e89b-12d3-a456-426614174000",
		"active",
		"Test Book",
		2023,
		"9781234567890",
		"Test description",
		"Fiction",
		200,
		"English",
		"Test Publisher",
		5,
		time.Now(),
		time.Now(),
		nil,
	)

	// Setup mock expectations for all iterations
	for i := 0; i < b.N; i++ {
		mock.ExpectQuery("SELECT").
			WithArgs("123e4567-e89b-12d3-a456-426614174000", 1).
			WillReturnRows(rows)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _, _ = repo.GetById(context.Background(), "123e4567-e89b-12d3-a456-426614174000")
		}
	})
}

func BenchmarkBookImpl_Insert_Parallel(b *testing.B) {
	b.ReportAllocs()

	_, mock, repo := SetupTestBooks(&testing.T{})

	book := entity.Books{
		ID:                "123e4567-e89b-12d3-a456-426614174000",
		Status:            entity.StatusBookActive,
		Title:             "Test Book",
		YearOfPublication: 2023,
		ISBN:              "9781234567890",
		Description:       "Test description",
		Genre:             "Fiction",
		Pages:             200,
		Language:          "English",
		Publisher:         "Test Publisher",
		Amount:            5,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	// Setup mock expectations for all iterations
	for i := 0; i < b.N; i++ {
		mock.ExpectBegin()
		mock.ExpectExec("INSERT INTO `books`").
			WithArgs(
				"123e4567-e89b-12d3-a456-426614174000",
				"active",
				"Test Book",
				2023,
				"9781234567890",
				"Test description",
				"Fiction",
				200,
				"English",
				"Test Publisher",
				5,
				sqlmock.AnyArg(),
				sqlmock.AnyArg(),
				nil,
			).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = repo.Insert(context.Background(), book)
		}
	})
}

// Memory allocation focused benchmarks
func BenchmarkBookImpl_GetById_Memory(b *testing.B) {
	b.ReportAllocs()

	_, mock, repo := SetupTestBooks(&testing.T{})

	rows := sqlmock.NewRows([]string{
		"id", "status", "title", "year_of_publication", "isbn",
		"description", "genre", "pages", "language", "publisher",
		"amount", "created_at", "updated_at", "deleted_at",
	}).AddRow(
		"123e4567-e89b-12d3-a456-426614174000",
		"active",
		"Test Book with a very long title that might cause memory allocation",
		2023,
		"9781234567890",
		"Test description with lots of text to test memory allocation patterns",
		"Fiction",
		200,
		"English",
		"Test Publisher with a long name",
		5,
		time.Now(),
		time.Now(),
		nil,
	)

	// Setup mock expectations for all iterations
	for i := 0; i < b.N; i++ {
		mock.ExpectQuery("SELECT").
			WithArgs("123e4567-e89b-12d3-a456-426614174000", 1).
			WillReturnRows(rows)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = repo.GetById(context.Background(), "123e4567-e89b-12d3-a456-426614174000")
	}
}

func BenchmarkBookImpl_GetAll_LargeDataset(b *testing.B) {
	b.ReportAllocs()

	_, mock, repo := SetupTestBooks(&testing.T{})

	query := &dto.QueryFilterGetBooks{
		Page:    1,
		PerPage: 100, // Large page size
		Sort:    "DESC",
	}

	// Setup mock expectations for all iterations
	for i := 0; i < b.N; i++ {
		// Count query
		countRows := sqlmock.NewRows([]string{"count"}).AddRow(10000)
		mock.ExpectQuery("SELECT").
			WithArgs("active").
			WillReturnRows(countRows)

		// Select query with large dataset
		rows := sqlmock.NewRows([]string{
			"id", "status", "title", "year_of_publication", "isbn",
			"description", "genre", "pages", "language", "publisher",
			"amount", "created_at", "updated_at", "deleted_at",
		})
		for j := 0; j < 100; j++ {
			rows.AddRow(
				"123e4567-e89b-12d3-a456-42661417400"+fmt.Sprintf("%d", j),
				"active",
				"Test Book "+fmt.Sprintf("%d", j)+" with a very long title",
				2023,
				"978123456789"+fmt.Sprintf("%d", j),
				"Test description with lots of text to test memory allocation",
				"Fiction",
				200,
				"English",
				"Test Publisher with a long name",
				5,
				time.Now(),
				time.Now(),
				nil,
			)
		}
		mock.ExpectQuery("SELECT").
			WithArgs("active", 1, 100).
			WillReturnRows(rows)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = repo.GetAll(context.Background(), query)
	}
}

func TestBookImpl_SoftDelete(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		mockSetup   func(mock sqlmock.Sqlmock)
		expectError bool
	}{
		{
			name: "successful soft delete",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			mockSetup: func(mock sqlmock.Sqlmock) {
				// First query to check if book exists and is active
				rows := sqlmock.NewRows([]string{
					"id", "status", "title", "year_of_publication", "isbn",
					"description", "genre", "pages", "language", "publisher",
					"amount", "created_at", "updated_at", "deleted_at",
				}).AddRow(
					"123e4567-e89b-12d3-a456-426614174000",
					"active",
					"Test Book",
					2023,
					"9781234567890",
					"Test description",
					"Fiction",
					200,
					"English",
					"Test Publisher",
					5,
					time.Now(),
					time.Now(),
					nil,
				)
				mock.ExpectQuery("SELECT").
					WithArgs("123e4567-e89b-12d3-a456-426614174000", "active", 1).
					WillReturnRows(rows)

				// Transaction setup
				mock.ExpectBegin()

				// Update query to set status to deactive
				mock.ExpectExec("UPDATE `books` SET").
					WithArgs(
						"deactive",
						sqlmock.AnyArg(), // updated_at
						"123e4567-e89b-12d3-a456-426614174000",
					).
					WillReturnResult(sqlmock.NewResult(0, 1))

				mock.ExpectCommit()
			},
			expectError: false,
		},
		{
			name: "book not found",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT").
					WithArgs("123e4567-e89b-12d3-a456-426614174000", "active", 1).
					WillReturnError(gorm.ErrRecordNotFound)
			},
			expectError: true,
		},
		{
			name: "book already deactive",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT").
					WithArgs("123e4567-e89b-12d3-a456-426614174000", "active", 1).
					WillReturnError(gorm.ErrRecordNotFound)
			},
			expectError: true,
		},
		{
			name: "database error during check",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT").
					WithArgs("123e4567-e89b-12d3-a456-426614174000", "active", 1).
					WillReturnError(gorm.ErrInvalidDB)
			},
			expectError: true,
		},
		{
			name: "database error during update",
			id:   "123e4567-e89b-12d3-a456-426614174000",
			mockSetup: func(mock sqlmock.Sqlmock) {
				// First query to check if book exists and is active
				rows := sqlmock.NewRows([]string{
					"id", "status", "title", "year_of_publication", "isbn",
					"description", "genre", "pages", "language", "publisher",
					"amount", "created_at", "updated_at", "deleted_at",
				}).AddRow(
					"123e4567-e89b-12d3-a456-426614174000",
					"active",
					"Test Book",
					2023,
					"9781234567890",
					"Test description",
					"Fiction",
					200,
					"English",
					"Test Publisher",
					5,
					time.Now(),
					time.Now(),
					nil,
				)
				mock.ExpectQuery("SELECT").
					WithArgs("123e4567-e89b-12d3-a456-426614174000", "active", 1).
					WillReturnRows(rows)

				// Transaction setup
				mock.ExpectBegin()

				// Update query error
				mock.ExpectExec("UPDATE `books` SET").
					WithArgs(
						"deactive",
						sqlmock.AnyArg(), // updated_at
						"123e4567-e89b-12d3-a456-426614174000",
					).
					WillReturnError(gorm.ErrInvalidDB)

				mock.ExpectRollback()
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, mock, repo := SetupTestBooks(t)
			tt.mockSetup(mock)

			err := repo.SoftDelete(context.Background(), tt.id)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func BenchmarkBookImpl_SoftDelete(b *testing.B) {
	b.ReportAllocs()

	_, mock, repo := SetupTestBooks(&testing.T{})

	// Setup mock expectations for all iterations
	for i := 0; i < b.N; i++ {
		// First query to check if book exists and is active
		rows := sqlmock.NewRows([]string{
			"id", "status", "title", "year_of_publication", "isbn",
			"description", "genre", "pages", "language", "publisher",
			"amount", "created_at", "updated_at", "deleted_at",
		}).AddRow(
			"123e4567-e89b-12d3-a456-426614174000",
			"active",
			"Test Book",
			2023,
			"9781234567890",
			"Test description",
			"Fiction",
			200,
			"English",
			"Test Publisher",
			5,
			time.Now(),
			time.Now(),
			nil,
		)
		mock.ExpectQuery("SELECT").
			WithArgs("123e4567-e89b-12d3-a456-426614174000", "active", 1).
			WillReturnRows(rows)

		// Transaction setup
		mock.ExpectBegin()

		// Update query to set status to deactive
		mock.ExpectExec("UPDATE `books` SET").
			WithArgs(
				"deactive",
				sqlmock.AnyArg(), // updated_at
				"123e4567-e89b-12d3-a456-426614174000",
			).
			WillReturnResult(sqlmock.NewResult(0, 1))

		mock.ExpectCommit()
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = repo.SoftDelete(context.Background(), "123e4567-e89b-12d3-a456-426614174000")
	}
}

// Test helper function to create a sample book entity
func createSampleBook() entity.Books {
	return entity.Books{
		ID:                "123e4567-e89b-12d3-a456-426614174000",
		Status:            entity.StatusBookActive,
		Title:             "Sample Book",
		YearOfPublication: 2023,
		ISBN:              "9781234567890",
		Description:       "Sample description",
		Genre:             "Fiction",
		Pages:             200,
		Language:          "English",
		Publisher:         "Sample Publisher",
		Amount:            5,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}
}

// Test helper function to create sample query filter
func createSampleQueryFilter() *dto.QueryFilterGetBooks {
	return &dto.QueryFilterGetBooks{
		Title:    "",
		Genre:    "",
		Language: "",
		Page:     0,
		PerPage:  10,
		Sort:     "DESC",
	}
}
