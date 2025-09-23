DB_USER=root
DB_PASSWORD=root
DB_HOST=127.0.0.1
DB_PORT=5432
DB_NAME=books-api
ENV=development
NAME=alter_table_users

migrate-new:
	sql-migrate new -env="${ENV}" -config="./config.yaml" $(NAME)

migrate-up:
	sql-migrate up -env="${ENV}" -config="./config.yaml" $(NAME)

run:
	go run cmd/main.go

swagger:
	~/go/bin/swag init -g cmd/main.go -o docs

swagger-serve:
	~/go/bin/swag init -g cmd/main.go -o docs && go run cmd/main.go

test:
	go test -v ./...

test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

test-repository:
	go test -v ./internal/repository/...

test-integration:
	go test -v ./internal/repository/integration_test.go

test-benchmark:
	go test -bench=. ./internal/repository/...

generate-mocks:
	cd internal/repository && mockery --name BooksRepository --case snake --output ./mocks --disable-version-string --with-expecter
	cd internal/repository && mockery --name UserRepository --case snake --output ./mocks --disable-version-string --with-expecter

.PHONY: migrate-new migration-up run swagger swagger-serve test test-coverage test-repository test-integration test-benchmark generate-mocks