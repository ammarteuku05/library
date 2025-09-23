package shared

import (
	"books-api/shared/errors"

	"github.com/labstack/echo"
)

type (
	BooksApiContext struct {
		echo.Context
	}
	// Success represents a successful API response
	// @Description Standard success response structure
	Success struct {
		Code    int         `json:"code" example:"200" description:"Response code"`
		Message string      `json:"message" example:"success" description:"Response message"`
		Data    interface{} `json:"data" description:"Response data"`
		Meta    interface{} `json:"meta,omitempty" description:"Additional metadata (e.g., pagination info)"`
	}

	// Failed represents a failed API response
	// @Description Standard error response structure
	Failed struct {
		Code    int    `json:"code" example:"400" description:"Error code"`
		Message string `json:"message" example:"failed" description:"Response message"`
		Error   string `json:"error" example:"Invalid request parameters" description:"Error message"`
	}
)

func (sc *BooksApiContext) Success(data interface{}) error {
	return sc.JSON(200, Success{
		Code:    200,
		Message: "success",
		Data:    data,
	})
}

func (sc *BooksApiContext) SuccessWithMeta(data, meta interface{}) error {
	return sc.JSON(200, Success{
		Code:    200,
		Message: "success",
		Data:    data,
		Meta:    meta,
	})
}

func (sc *BooksApiContext) Fail(err error) error {
	var (
		ed = errors.ExtractError(err)
	)

	return sc.JSON(ed.HttpCode, Failed{
		Code:    ed.Code,
		Message: "failed",
		Error:   ed.Message,
	})
}

func NewEmptyContext(parent echo.Context) *BooksApiContext {
	return &BooksApiContext{parent}
}
