package repository

import (
	"books-api/internal/entity"
	"books-api/shared"
	"books-api/shared/dto"
	"books-api/shared/errors"
	"context"
	"fmt"

	"gorm.io/gorm"
)

//go:generate mockery --name BooksRepository --case snake --output ./mocks --disable-version-string --with-expecter
type (
	// BooksRepository is
	BooksRepository interface {
		Insert(ctx context.Context, req entity.Books) error
		GetById(ctx context.Context, id string) (*entity.Books, bool, error)
		GetByISBN(ctx context.Context, isbn string) (*entity.Books, bool, error)
		GetAll(ctx context.Context, query *dto.QueryFilterGetBooks) (*[]entity.Books, int, error)
		Updates(ctx context.Context, id string, mapUpdate map[string]interface{}) error
		SoftDelete(ctx context.Context, id string) error
	}

	bookImpl struct {
		shared.Deps
	}
)

// NewBooksRepository is
func NewBooksRepository(deps shared.Deps) BooksRepository {
	return &bookImpl{Deps: deps}
}

func (s *bookImpl) Insert(ctx context.Context, req entity.Books) error {
	if err := s.DB.Create(&req).Error; err != nil {
		return err
	}

	return nil
}

func (s *bookImpl) GetAll(ctx context.Context, query *dto.QueryFilterGetBooks) (*[]entity.Books, int, error) {
	var (
		count int64
		books []entity.Books
	)

	q := s.DB.Model(&books).Where("status =?", entity.StatusBookActive)

	if query.Title != "" {
		q.Where("title LIKE (?)", fmt.Sprintf("%%%s%%", query.Title))
	}

	if query.Genre != "" {
		q.Where("genre LIKE (?)", fmt.Sprintf("%%%s%%", query.Genre))
	}

	if query.Language != "" {
		q.Where("language LIKE (?)", fmt.Sprintf("%%%s%%", query.Language))
	}

	if query.Sort == "" {
		query.Sort = "DESC"
	}

	if err := q.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	if err := q.Limit(query.PerPage).Offset(query.Page).Order(fmt.Sprintf("created_at %s", query.Sort)).Scan(&books).Error; err != nil {
		return nil, 0, err
	}

	return &books, int(count), nil

}

func (s *bookImpl) GetById(ctx context.Context, id string) (*entity.Books, bool, error) {
	var (
		err  error
		book *entity.Books
	)

	if err = s.DB.Where("id = ?", id).First(&book).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, false, errors.ErrRecordNotFound
		}
		return nil, false, err
	}

	return book, true, nil
}

func (s *bookImpl) GetByISBN(ctx context.Context, isbn string) (*entity.Books, bool, error) {
	var (
		err  error
		book *entity.Books
	)

	if err = s.DB.Where("isbn = ?", isbn).First(&book).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, false, errors.ErrRecordNotFound
		}
		return nil, false, err
	}

	return book, true, nil
}

func (repos *bookImpl) Updates(ctx context.Context, id string, mapUpdate map[string]interface{}) error {
	var (
		err  error
		book entity.Books
	)

	if err = repos.DB.Model(&book).Where("id = ? AND status=?", id, entity.StatusBookActive).Updates(mapUpdate).Error; err != nil {
		return err
	}

	return nil

}

func (repos *bookImpl) SoftDelete(ctx context.Context, id string) error {
	var (
		err  error
		book entity.Books
	)

	// First check if the book exists and is active
	if err = repos.DB.Where("id = ? AND status = ?", id, entity.StatusBookActive).First(&book).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.ErrRecordNotFound
		}
		return err
	}

	// Perform soft delete by updating status to deactive
	if err = repos.DB.Model(&book).Where("id = ?", id).Updates(map[string]interface{}{
		"status":     entity.StatusBookDeactive,
		"updated_at": gorm.Expr("NOW()"),
	}).Error; err != nil {
		return err
	}

	return nil
}
