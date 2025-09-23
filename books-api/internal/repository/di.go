package repository

import "go.uber.org/dig"

type (
	//Holder is
	Holder struct {
		dig.In

		BooksRepository BooksRepository
		UserRepository  UserRepository
	}
)

// Register is
func Register(container *dig.Container) error {
	if err := container.Provide(NewBooksRepository); err != nil {
		return err
	}

	if err := container.Provide(NewUserRepository); err != nil {
		return err
	}

	return nil
}
