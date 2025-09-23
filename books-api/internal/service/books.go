package service

import (
	"books-api/internal/entity"
	"books-api/internal/repository"
	"books-api/shared"
	"books-api/shared/dto"
	"books-api/shared/errors"
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type (
	// BooksApiService is
	BooksApiService interface {
		InsertBooks(ctx context.Context, req *dto.BooksRequest) error
		UpdateBooks(ctx context.Context, req *dto.BooksRequest) error
		GetBooks(ctx context.Context, req *dto.QueryFilterGetBooks) (*[]entity.Books, int, error)
		GetBookById(ctx context.Context, id string) (*entity.Books, bool, error)
		DeleteBook(ctx context.Context, id string) error
	}

	booksApiImpl struct {
		repo repository.Holder
		deps shared.Deps
	}
)

// NewBooksApiService is
func NewBooksApiService(repo repository.Holder, deps shared.Deps) BooksApiService {
	return &booksApiImpl{
		repo: repo,
		deps: deps,
	}
}

func (s *booksApiImpl) InsertBooks(ctx context.Context, req *dto.BooksRequest) error {
	book, check, err := s.repo.BooksRepository.GetByISBN(ctx, req.ISBN)
	if err != errors.ErrRecordNotFound && err != nil {
		return err
	}

	if check {
		err = s.repo.BooksRepository.Updates(ctx, book.ID, map[string]interface{}{
			"amount":     book.Amount + req.Amount,
			"updated_at": time.Now(),
		})
		if err != nil {
			return err
		}
	} else {
		fmt.Println("kesini ngk")
		id := uuid.NewString()
		err = s.repo.BooksRepository.Insert(ctx, entity.Books{
			ID:                id,
			Status:            entity.StatusBookActive,
			Title:             req.Title,
			YearOfPublication: req.YearOfPublication,
			ISBN:              req.ISBN,
			Description:       req.Description,
			Genre:             req.Genre,
			Pages:             req.Pages,
			Language:          req.Language,
			Publisher:         req.Publisher,
			Amount:            req.Amount,
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
		})

		if err != nil {
			return err
		}
	}

	return nil
}

func (s *booksApiImpl) UpdateBooks(ctx context.Context, req *dto.BooksRequest) error {
	err := s.repo.BooksRepository.Updates(ctx, req.ID, map[string]interface{}{
		"title":               req.Title,
		"year_of_publication": req.YearOfPublication,
		"isbn":                req.ISBN,
		"description":         req.Description,
		"genre":               req.Genre,
		"pages":               req.Pages,
		"language":            req.Language,
		"publisher":           req.Publisher,
		"amount":              req.Amount,
		"updated_at":          time.Now(),
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *booksApiImpl) GetBooks(ctx context.Context, req *dto.QueryFilterGetBooks) (*[]entity.Books, int, error) {
	fmt.Printf("req %+v", req)
	return s.repo.BooksRepository.GetAll(ctx, req)
}

func (s *booksApiImpl) GetBookById(ctx context.Context, id string) (*entity.Books, bool, error) {
	return s.repo.BooksRepository.GetById(ctx, id)
}

func (s *booksApiImpl) DeleteBook(ctx context.Context, id string) error {
	return s.repo.BooksRepository.SoftDelete(ctx, id)
}
