package dto

// QueryFilterGetBooks represents query parameters for filtering books
// @Description Query parameters for filtering, pagination, and sorting books
type QueryFilterGetBooks struct {
	Title    string `query:"title" example:"The Great Gatsby" description:"Filter by title"`
	Genre    string `query:"genre" example:"Fiction" description:"Filter by genre"`
	Language string `query:"language" example:"English" description:"Filter by language"`
	Page     int    `query:"page" example:"10" description:"Number of records to return (default: 10, max: 100)"`
	PerPage  int    `query:"per_page" example:"10" description:"Number of records to skip (default: 10)"`
	Sort     string `query:"sort" example:"title" description:"Sort field (created_at)" binding:"omitempty,oneof=title year_of_publication created_at"`
}

// BooksRequest represents book data for create/update operations
// @Description Book data structure for API requests with validation constraints
type BooksRequest struct {
	ID                string `json:"id" example:"123e4567-e89b-12d3-a456-426614174000" description:"Book ID (required for updates)" binding:"omitempty,uuid"`
	Status            string `json:"status" example:"available" description:"Book status" binding:"required" enums:"active,deactive"`
	Title             string `json:"title" example:"The Great Gatsby" description:"Book title" binding:"required,min=1,max=200"`
	YearOfPublication int    `json:"year_of_publication" example:"1925" description:"Year of publication" binding:"required,min=1000,max=2100"`
	ISBN              string `json:"isbn" example:"9780743273565" description:"ISBN number (10 or 13 digits)" binding:"required,len=10|len=13"`
	Description       string `json:"description" example:"A story of the fabulously wealthy Jay Gatsby" description:"Book description" binding:"required,min=10,max=2000"`
	Amount            int    `json:"amount" example:"5" description:"Number of copies available" binding:"required,min=1,max=1000"`
	Genre             string `json:"genre" example:"Fiction" description:"Book genre" binding:"required,min=2,max=50"`
	Pages             int    `json:"pages" example:"180" description:"Number of pages" binding:"required,min=1,max=10000"`
	Language          string `json:"language" example:"English" description:"Book language" binding:"required,min=2,max=50"`
	Publisher         string `json:"publisher" example:"Scribner" description:"Publisher name" binding:"required,min=2,max=100"`
}
