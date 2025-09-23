import { apiService, ApiResponse } from './api';
import { Book, BookFormData } from '@/types/book';

const PATH_ENDPOINT_BOOKS = "/books-api"
// Single Book structure
export interface BookRes {
  id: string;
  status: string;
  title: string;
  year_of_publication: number;
  isbn: string;
  description: string;
  genre: string;
  pages: number;
  language: string;
  publisher: string;
  amount: number;
  created_at: string;
  updated_at: string;
}

// Pagination wrapper for Books
export interface BooksResponse {
  page: number;
  per_page: number;
  total_page: number;
  total_data: number;
  items: Book[];
}

// Generic API response wrapper
export interface ResponseApi<T> {
  code: number;
  message: string;
  data: T;
}
// Books service functions
export const booksService = {
  // Get all books
  async getBooks(
    page: number,
    per_page: number,
    filters?: { title?: string; genre?: string; language?: string }
  ): Promise<ApiResponse<BooksResponse>> {
    const params = new URLSearchParams();
    params.set('page', String(page));
    params.set('per_page', String(per_page));
    if (filters) {
      if (filters.title) params.set('title', filters.title);
      if (filters.genre) params.set('genre', filters.genre);
      if (filters.language) params.set('language', filters.language);
    }
    return apiService.get<BooksResponse>(`${PATH_ENDPOINT_BOOKS}/get-all?${params.toString()}`);
  },

  // Get book by ID
  async getBookById(id: string): Promise<ApiResponse<Book>> {
    return apiService.get<Book>(`${PATH_ENDPOINT_BOOKS}/get/${id}`);
  },

  // Create new book
  async createBook(bookData: BookFormData): Promise<ApiResponse<Book>> {
    console.log('Creating book with data:', bookData);
    return apiService.post<Book>(`${PATH_ENDPOINT_BOOKS}/insert`, bookData);
  },

  // Update book
  async updateBook(id: string, bookData: BookFormData): Promise<ApiResponse<Book>> {
    const requestBody = { ...bookData, id };
    return apiService.put<Book>(`${PATH_ENDPOINT_BOOKS}/update`, requestBody);
  },

  // Delete book
  async deleteBook(id: string): Promise<ApiResponse<void>> {
    return apiService.delete<void>(`${PATH_ENDPOINT_BOOKS}/delete/${id}`);
  },
};
