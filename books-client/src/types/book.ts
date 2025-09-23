export interface Book {
  id: string;
  title: string;
  year_of_publication: number;
  isbn?: string;
  description?: string;
  coverImage?: string;
  genre?: string;
  pages?: number;
  amount?: number;
  language?: string;
  publisher?: string;
  created_at: string;
  updated_at: string;
}

export interface BookFormData {
  title: string;
  year_of_publication: number;
  isbn?: string;
  description?: string;
  genre?: string;
  pages?: number;
  amount?: number;
  language?: string;
  publisher?: string;
}

export interface BooksState {
  books: Book[];
  selectedBook: Book | null;
  loading: boolean;
  error: string | null;
  isAddModalOpen: boolean;
  isEditModalOpen: boolean;
  isDeleteModalOpen: boolean;
  searchQuery: {
    title: string;
    genre: string;
    language: string;
  };
  sortBy: 'title' | 'author' | 'year';
  sortOrder: 'asc' | 'desc';
  page: number; // Current page
  per_page: number; // Items per page
  total_page: number; // Total pages
  total_data: number; // Total data count
}