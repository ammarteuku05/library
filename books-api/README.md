# library

# Swagger Documentation

This project includes comprehensive Swagger/OpenAPI documentation for all API endpoints.

## Quick Start

### 1. Install Swagger CLI (if not already installed)
```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

### 2. Generate Documentation
```bash
make swagger
```

### 3. Run the Application
```bash
make run
```

### 4. Access Swagger UI
Open your browser and navigate to:
```
http://localhost:3000/swagger/index.html
```

## Available Endpoints

### Authentication Endpoints
- **POST** `/v1/user-api/register` - Register a new user
- **POST** `/v1/user-api/login` - User login (returns JWT token)

### Books Endpoints (Requires Authentication)
- **GET** `/v1/books-api/get-all` - Get all books (with optional filtering)
- **GET** `/v1/books-api/get/{id}` - Get book by ID
- **POST** `/v1/books-api/insert` - Insert new book (Admin only)
- **PUT** `/v1/books-api/update` - Update book (Admin only)

## Authentication

Most book endpoints require authentication. Use the JWT token returned from the login endpoint:

1. Login with valid credentials
2. Copy the JWT token from the response
3. Use it in the Authorization header: `Bearer <your-token>`

## Testing the API

### 1. Register a User
```bash
curl -X POST http://localhost:3000/v1/user-api/register \
  -H "Content-Type: application/json" \
  -d '{
    "full_name": "John Doe",
    "email": "john.doe@example.com",
    "password": "password123",
    "role": "user"
  }'
```

### 2. Login
```bash
curl -X POST http://localhost:3000/v1/user-api/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john.doe@example.com",
    "password": "password123"
  }'
```

### 3. Get Books (with authentication)
```bash
curl -X GET http://localhost:3000/v1/books-api/get-all \
  -H "Authorization: Bearer <your-jwt-token>"
```

## Make Commands

- `make swagger` - Generate Swagger documentation
- `make swagger-serve` - Generate docs and run the application
- `make run` - Run the application
- `make migrate-up` - Run database migrations
- `make migrate-new` - Create new migration

## Documentation Features

- **Interactive API Explorer**: Test endpoints directly from the browser
- **Request/Response Examples**: See example data for all endpoints
- **Authentication Support**: Built-in JWT token testing
- **Model Definitions**: Complete data structure documentation
- **Error Responses**: Detailed error response examples

## File Structure

```
docs/
├── docs.go          # Generated Swagger documentation
├── swagger.json     # JSON format documentation
└── swagger.yaml     # YAML format documentation
```

## Customization

To modify the Swagger documentation:

1. Update the annotations in controller files (e.g., `controller/books.go`, `controller/user.go`)
2. Modify model definitions in DTO files (`shared/dto/`)
3. Update the main documentation in `docs/docs.go`
4. Regenerate with `make swagger`

## Troubleshooting

### Documentation not updating
- Ensure you've run `make swagger` after making changes
- Check that all imports are correct in your Go files
- Verify that Swagger annotations are properly formatted

### Authentication issues
- Make sure you're using the correct JWT token format
- Check that the token hasn't expired
- Verify the Authorization header format: `Bearer <token>`

### CORS issues
- The API is configured to allow all origins (`*`)
- If you encounter CORS issues, check the middleware configuration in `controller/di.go`
