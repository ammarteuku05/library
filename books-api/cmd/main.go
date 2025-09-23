package main

import (
	"books-api/controller"
	"books-api/di"
	"books-api/docs"
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo"

	"books-api/shared"
)

func main() {
	// Initialize Swagger documentation
	docs.SwaggerInfo.Title = "Books API"
	docs.SwaggerInfo.Description = "A comprehensive library management API with authentication and book management features."
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = "localhost:3000"
	docs.SwaggerInfo.BasePath = "/"
	docs.SwaggerInfo.Schemes = []string{"http"}

	err := di.Container.Invoke(func(deps shared.Deps, ch controller.Holder) error {
		var (
			sig    = make(chan os.Signal, 1)
			app    = echo.New()
			parent = context.Background()
		)

		ch.SetupRoutes(app)
		go func() {
			if err := app.Start(":3000"); err != nil {
				deps.Logger.Errorf("failed to start server %s", err)
				sig <- syscall.SIGTERM
			}
		}()

		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig

		deps.Logger.Info("shutdown app and closing resources ...")
		ctx, cancel := context.WithTimeout(parent, 30*time.Second)
		_ = app.Shutdown(ctx)
		cancel()
		deps.Logger.Info("application terminated ...")
		return nil
	})

	if err != nil {
		fmt.Println(err)
		panic(err)
	}
}
