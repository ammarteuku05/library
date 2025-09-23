package controller

import (
	"books-api/internal/service"
	"books-api/shared"
	"books-api/shared/dto"
	"books-api/shared/errors"

	"github.com/labstack/echo"
)

type (
	//UserController is
	UserController struct {
		services service.Holder
		deps     shared.Deps
	}
)

// NewUserController is
func NewUserController(services service.Holder, deps shared.Deps) (*UserController, error) {
	return &UserController{
		services: services,
		deps:     deps,
	}, nil
}

// Login godoc
// @Summary User login
// @Description Authenticate user and return JWT token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.LoginUser true "Login credentials"
// @Success 200 {object} shared.Success "Login successful"
// @Failure 400 {object} shared.Failed "Bad request"
// @Failure 401 {object} shared.Failed "Invalid credentials"
// @Router /v1/user-api/login [post]
func (ctrl *UserController) Login(ctx echo.Context) error {
	var (
		pctx    = shared.NewEmptyContext(ctx)
		context = pctx.Request().Context()
		request = new(dto.LoginUser)
	)

	if err := ctx.Bind(request); err != nil {
		return pctx.Fail(errors.ErrBindingRequest(err.Error()))
	}
	if err := ctx.Validate(request); err != nil {
		return pctx.Fail(errors.ErrValidationRequest(err.Error()))
	}

	user, err := ctrl.services.UserService.LoginUser(context, request)
	if err != nil {
		return pctx.Fail(err)
	}

	return pctx.Success(user)
}

// Register godoc
// @Summary User registration
// @Description Register a new user account
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.RegisterUser true "User registration data"
// @Success 200 {object} shared.Success "Registration successful"
// @Failure 400 {object} shared.Failed "Bad request"
// @Router /v1/user-api/register [post]
func (ctrl *UserController) Register(ctx echo.Context) error {
	var (
		pctx    = shared.NewEmptyContext(ctx)
		context = pctx.Request().Context()
		request = new(dto.RegisterUser)
	)
	if err := ctx.Bind(request); err != nil {
		return pctx.Fail(errors.ErrBindingRequest(err.Error()))
	}

	if err := ctx.Validate(request); err != nil {
		return pctx.Fail(errors.ErrValidationRequest(err.Error()))
	}

	err := ctrl.services.UserService.RegisterUser(context, request)
	if err != nil {
		return pctx.Fail(err)
	}

	return pctx.Success(nil)
}
