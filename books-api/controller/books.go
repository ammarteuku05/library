package controller

import (
	"books-api/internal/service"
	"books-api/shared"
	"books-api/shared/dto"
	"books-api/shared/errors"

	"github.com/labstack/echo"
)

type (
	//BooksApiController is
	BooksApiController struct {
		services service.Holder
		deps     shared.Deps
	}
)

// NewBooksApiController is
func NewBooksApiController(services service.Holder, deps shared.Deps) (*BooksApiController, error) {
	return &BooksApiController{
		services: services,
		deps:     deps,
	}, nil
}

// InsertBooks godoc
// @Summary Insert new book
// @Description Insert a new book (Admin only)
// @Tags Books
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.BooksRequest true "Book data"
// @Success 200 {object} shared.Success "Book inserted successfully"
// @Failure 400 {object} shared.Failed "Bad request"
// @Failure 401 {object} shared.Failed "Unauthorized"
// @Failure 403 {object} shared.Failed "Admin access required"
// @Router /v1/books-api/insert [post]
func (ctrl *BooksApiController) InsertBooks(ctx echo.Context) error {
	var (
		bctx    = shared.NewEmptyContext(ctx)
		context = bctx.Request().Context()
		request = new(dto.BooksRequest)
	)
	if err := ctx.Bind(request); err != nil {
		return bctx.Fail(errors.ErrBindingRequest(err.Error()))
	}
	if err := ctx.Validate(request); err != nil {
		return bctx.Fail(errors.ErrValidationRequest(err.Error()))
	}

	err := ctrl.services.BooksApiService.InsertBooks(context, request)
	if err != nil {
		return bctx.Fail(err)
	}

	return bctx.Success(nil)
}

// UpdateBooks godoc
// @Summary Update book
// @Description Update an existing book (Admin only)
// @Tags Books
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.BooksRequest true "Book data with ID"
// @Success 200 {object} shared.Success "Book updated successfully"
// @Failure 400 {object} shared.Failed "Bad request"
// @Failure 401 {object} shared.Failed "Unauthorized"
// @Failure 403 {object} shared.Failed "Admin access required"
// @Router /v1/books-api/update [put]
func (ctrl *BooksApiController) UpdateBooks(ctx echo.Context) error {
	var (
		bctx    = shared.NewEmptyContext(ctx)
		context = bctx.Request().Context()
		request = new(dto.BooksRequest)
	)

	if err := ctx.Bind(request); err != nil {
		return bctx.Fail(errors.ErrBindingRequest(err.Error()))
	}
	if err := ctx.Validate(request); err != nil {
		return bctx.Fail(errors.ErrValidationRequest(err.Error()))
	}

	err := ctrl.services.BooksApiService.UpdateBooks(context, request)
	if err != nil {
		return bctx.Fail(err)
	}

	return bctx.Success(nil)
}

// GetBooks godoc
// @Summary Get all books
// @Description Get all books with optional filtering, pagination, and sorting
// @Tags Books
// @Produce json
// @Security BearerAuth
// @Param title query string false "Filter by title"
// @Param genre query string false "Filter by genre"
// @Param language query string false "Filter by language"
// @Param page query int false "Page number for pagination (default: 1)" default(1) minimum(1)
// @Param per_page query int false "Number of records per page (default: 10, max: 100)" default(10) minimum(1) maximum(100)
// @Param sort query string false "Sort field (title, year_of_publication, created_at)" Enums(title,year_of_publication,created_at) default(title)
// @Success 200 {object} shared.Success "Books retrieved successfully with pagination metadata"
// @Failure 400 {object} shared.Failed "Bad request - invalid query parameters"
// @Failure 401 {object} shared.Failed "Unauthorized"
// @Router /v1/books-api/get-all [get]
func (ctrl *BooksApiController) GetBooks(ctx echo.Context) error {
	var (
		bctx    = shared.NewEmptyContext(ctx)
		context = bctx.Request().Context()
		request = new(dto.QueryFilterGetBooks)
	)

	pages := ctrl.deps.NewPaginationFromRequest(ctx.Request())
	if err := ctx.Bind(request); err != nil {
		return bctx.Fail(errors.ErrBindingRequest(err.Error()))
	}

	if err := ctx.Validate(request); err != nil {
		return bctx.Fail(errors.ErrValidationRequest(err.Error()))
	}

	request.PerPage = pages.Limit()
	request.Page = pages.Offset()

	books, total, err := ctrl.services.BooksApiService.GetBooks(context, request)
	if err != nil {
		return bctx.Fail(err)
	}
	pages.SetData(books, total)

	return bctx.Success(pages)
}

// GetBookById godoc
// @Summary Get book by ID
// @Description Get a specific book by ID
// @Tags Books
// @Produce json
// @Security BearerAuth
// @Param id path string true "Book ID"
// @Success 200 {object} shared.Success "Book retrieved successfully"
// @Failure 401 {object} shared.Failed "Unauthorized"
// @Failure 404 {object} shared.Failed "Book not found"
// @Router /v1/books-api/get/{id} [get]
func (ctrl *BooksApiController) GetBookById(ctx echo.Context) error {
	var (
		bctx    = shared.NewEmptyContext(ctx)
		context = bctx.Request().Context()
	)

	book, _, err := ctrl.services.BooksApiService.GetBookById(context, ctx.Param("id"))
	if err != nil {
		return bctx.Fail(err)
	}

	return bctx.Success(book)
}

// DeleteBook godoc
// @Summary Delete book (soft delete)
// @Description Soft delete a book by setting its status to deactive (Admin only)
// @Tags Books
// @Produce json
// @Security BearerAuth
// @Param id path string true "Book ID"
// @Success 200 {object} shared.Success "Book deleted successfully"
// @Failure 400 {object} shared.Failed "Bad request"
// @Failure 401 {object} shared.Failed "Unauthorized"
// @Failure 403 {object} shared.Failed "Admin access required"
// @Failure 404 {object} shared.Failed "Book not found"
// @Router /v1/books-api/delete/{id} [delete]
func (ctrl *BooksApiController) DeleteBook(ctx echo.Context) error {
	var (
		bctx    = shared.NewEmptyContext(ctx)
		context = bctx.Request().Context()
	)

	id := ctx.Param("id")
	if id == "" {
		return bctx.Fail(errors.ErrBindingRequest("book ID is required"))
	}

	err := ctrl.services.BooksApiService.DeleteBook(context, id)
	if err != nil {
		return bctx.Fail(err)
	}

	return bctx.Success(nil)
}
