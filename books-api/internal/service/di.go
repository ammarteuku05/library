package service

import "go.uber.org/dig"

type (
	Holder struct {
		dig.In
		BooksApiService BooksApiService
		UserService     UserService
	}
)

func Register(container *dig.Container) error {
	if err := container.Provide(NewBooksApiService); err != nil {
		return err
	}

	if err := container.Provide(NewUserService); err != nil {
		return err
	}

	return nil
}
