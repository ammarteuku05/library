package controller

import (
	"books-api/docs"
	"books-api/shared"
	"books-api/shared/errors"
	"net/http"

	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"
	"go.uber.org/dig"
)

type (
	Holder struct {
		dig.In

		Deps shared.Deps

		BooksApiController *BooksApiController
		UserController     *UserController
	}
)

func Register(container *dig.Container) error {
	if err := container.Provide(NewBooksApiController); err != nil {
		return err
	}

	if err := container.Provide(NewUserController); err != nil {
		return err
	}

	return nil
}

func (h *Holder) SetupRoutes(app *echo.Echo) {

	app.Validator = h.Deps.CustomValidator
	app.HTTPErrorHandler = h.ErrorHandler

	app.Use(middleware.Recover())
	app.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPut, http.MethodPost, http.MethodDelete},
	}))

	// Swagger documentation route
	app.GET("/swagger/*", func(c echo.Context) error {
		path := c.Request().URL.Path
		if path == "/swagger/" || path == "/swagger" {
			path = "/swagger/index.html"
		}

		// Serve Swagger UI files
		if path == "/swagger/index.html" {
			return c.HTML(200, getSwaggerHTML())
		}

		if path == "/swagger/doc.json" {
			// Get the actual JSON content from the generated docs
			swaggerJSON := docs.SwaggerInfo.ReadDoc()
			c.Response().Header().Set("Content-Type", "application/json")
			return c.String(200, swaggerJSON)
		}

		return c.JSON(404, map[string]string{"error": "Not found"})
	})

	v1 := app.Group("/v1")
	booksApiRoute := v1.Group("/books-api")
	userApiRoute := v1.Group("/user-api")
	userApiRoute.POST("/register", h.UserController.Register)
	userApiRoute.POST("/login", h.UserController.Login)

	booksApiRoute.Use(MustLoggedIn(h.Deps.Config.JwtSecret))
	booksApiRoute.POST("/insert", h.BooksApiController.InsertBooks, AdminMiddleware())
	booksApiRoute.PUT("/update", h.BooksApiController.UpdateBooks, AdminMiddleware())
	booksApiRoute.GET("/get-all", h.BooksApiController.GetBooks)
	booksApiRoute.GET("/get/:id", h.BooksApiController.GetBookById)
	booksApiRoute.DELETE("/delete/:id", h.BooksApiController.DeleteBook, AdminMiddleware())

}

func (h *Holder) ErrorHandler(err error, ctx echo.Context) {
	var (
		sctx, ok = ctx.(*shared.BooksApiContext)
	)

	if !ok {
		sctx = shared.NewEmptyContext(ctx)
	}

	e, ok := err.(*echo.HTTPError)
	if ok {
		msg, ok := e.Message.(string)
		if !ok {
			msg = err.Error()
		}
		err = errors.ErrBase.New(msg).WithProperty(errors.ErrCodeProperty, e.Code).WithProperty(errors.ErrHttpCodeProperty, e.Code)
	}

	h.Deps.Logger.Errorf(
		"path=%s error=%s",
		sctx.Path(),
		err,
	)

	_ = sctx.Fail(err)
}

func getSwaggerHTML() string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>Books API Documentation</title>
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@4.15.5/swagger-ui.css" />
    <style>
        html {
            box-sizing: border-box;
            overflow: -moz-scrollbars-vertical;
            overflow-y: scroll;
        }
        *, *:before, *:after {
            box-sizing: inherit;
        }
        body {
            margin:0;
            background: #fafafa;
        }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@4.15.5/swagger-ui-bundle.js"></script>
    <script src="https://unpkg.com/swagger-ui-dist@4.15.5/swagger-ui-standalone-preset.js"></script>
    <script>
        window.onload = function() {
            const ui = SwaggerUIBundle({
                url: '/swagger/doc.json',
                dom_id: '#swagger-ui',
                deepLinking: true,
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],
                plugins: [
                    SwaggerUIBundle.plugins.DownloadUrl
                ],
                layout: "StandaloneLayout"
            });
        };
    </script>
</body>
</html>`
}
