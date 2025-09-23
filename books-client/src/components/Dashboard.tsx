import { useMemo, useState } from 'react';
import { useAppDispatch, useAppSelector } from '@/hooks/redux';
import { openAddModal, setSearchQuery, setSortBy, setSortOrder, fetchBooks } from '@/store/slices/booksSlice';
import { logoutUser } from '@/store/slices/authSlice';
import { BookCard } from '@/components/BookCard';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Plus, Search, BookOpen, Filter, ArrowUp, ArrowDown } from 'lucide-react';
import { Book } from '@/types/book';
import { useNavigate } from 'react-router-dom';
import { useEffect } from 'react';

interface DashboardProps {
  onViewBook: (book: Book) => void;
  books: Book[]; // Add books prop to accept paginated books
}

export const Dashboard = ({ onViewBook, books }: DashboardProps) => {
  const dispatch = useAppDispatch();
  const navigate = useNavigate();
  const { loading, searchQuery, sortBy, sortOrder, total_data, per_page } = useAppSelector((state) => state.books);

  const [localSearch, setLocalSearch] = useState({
    title: searchQuery.title || '',
    genre: searchQuery.genre || '',
    language: searchQuery.language || '',
  });
  const [searchSubmitted, setSearchSubmitted] = useState(false);
  const [noResultsForSearch, setNoResultsForSearch] = useState(false);

  const handleAddBook = () => dispatch(openAddModal());
 
  // 👇 fetch on page load (refresh / navigate)
  useEffect(() => {
    const perPage = per_page || 10;
    dispatch(fetchBooks({ page: 1, per_page: perPage, filters: searchQuery }));
  }, [dispatch, per_page, searchQuery]);


  const handleGetAllBooks = async () => {
    // Apply current local filters to the global searchQuery in the store
    dispatch(setSearchQuery({ field: 'title', value: localSearch.title }));
    dispatch(setSearchQuery({ field: 'genre', value: localSearch.genre }));
    dispatch(setSearchQuery({ field: 'language', value: localSearch.language }));

    setSearchSubmitted(true);
    setNoResultsForSearch(false);

    // Fetch first page using current per_page and include filters
    const perPage = per_page || 10;
    const actionResult = await dispatch(fetchBooks({ page: 1, per_page: perPage, filters: { title: localSearch.title, genre: localSearch.genre, language: localSearch.language } }));

    // Thunk action returns object with type and payload on fulfilled
    function isThunkResultWithPayload(obj: unknown): obj is { type: string; payload?: { items?: unknown } } {
      return typeof obj === 'object' && obj !== null && 'type' in obj;
    }

    if (isThunkResultWithPayload(actionResult)) {
      if (actionResult.type.endsWith('/fulfilled')) {
        const items = actionResult.payload?.items;
        setNoResultsForSearch(Array.isArray(items) ? items.length === 0 : false);
      } else {
        setNoResultsForSearch(false);
      }
    } else {
      setNoResultsForSearch(false);
    }
  };

  const handleSearchChange = (field: keyof typeof localSearch, value: string) => {
    // only update local state; dispatch will happen when user clicks Submit
    setLocalSearch((prev) => ({ ...prev, [field]: value }));
  };

  const { user: currentUser } = useAppSelector((state) => state.auth);
  const filtersActive = Boolean(searchQuery.title || searchQuery.genre || searchQuery.language);

  const handleClearFilters = () => {
    // Clear global searchQuery
    dispatch(setSearchQuery({ field: 'title', value: '' }));
    dispatch(setSearchQuery({ field: 'genre', value: '' }));
    dispatch(setSearchQuery({ field: 'language', value: '' }));
    // Clear local inputs
    setLocalSearch({ title: '', genre: '', language: '' });
    setSearchSubmitted(false);
    setNoResultsForSearch(false);
    // Fetch all books (no filters)
    const perPage = per_page || 10;
    dispatch(fetchBooks({ page: 1, per_page: perPage, filters: {} }));
  };

  return (
    <div className="min-h-screen bg-gradient-hero">
      {/* Header */}
      <div className="border-b border-border/20 bg-background/5 backdrop-blur-sm">
        <div className="container mx-auto px-4 py-6">
          <div className="flex items-center justify-between gap-6">
            <div>
              <h1 className="text-3xl font-bold bg-gradient-primary bg-clip-text text-transparent">Book Library</h1>
              <p className="text-muted-foreground mt-1">Manage your collection of {books.length} books</p>
            </div>

            <div className="flex-shrink-0">
              {currentUser?.role === 'admin' && (
                <Button onClick={handleAddBook} variant="gradient">
                  <Plus className="h-4 w-4" />
                  Add Your First Book
                </Button>
              )}
            </div>
          </div>
        </div>
      </div>

      {/* Filters and Search */}
      <div className="container mx-auto px-4 py-6">
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 items-center mb-4">
          <Input
            placeholder="Filter by title"
            value={localSearch.title}
            onChange={(e) => handleSearchChange('title', e.target.value)}
            className="w-full"
          />
          <Input
            placeholder="Filter by genre"
            value={localSearch.genre}
            onChange={(e) => handleSearchChange('genre', e.target.value)}
            className="w-full"
          />
          <Input
            placeholder="Filter by language"
            value={localSearch.language}
            onChange={(e) => handleSearchChange('language', e.target.value)}
            className="w-full"
          />

          <div className="flex justify-end items-center gap-3">
            <Button
              onClick={handleGetAllBooks}
              variant="outline"
              size="lg"
              className="self-start lg:self-auto"
            >
              Submit
            </Button>
          </div>
        </div>

        {/* Books Grid */}
        {books.length === 0 ? (
          filtersActive ? (
            <div className="text-center py-12">
              <BookOpen className="h-16 w-16 mx-auto mb-4 text-muted-foreground" />
              <h3 className="text-xl font-semibold mb-2">No books found</h3>
              <p className="text-muted-foreground mb-6">We couldn't find any books matching your filters.</p>
              <div className="flex items-center justify-center gap-2">
                <Button onClick={handleClearFilters} variant="outline">Clear filters</Button>
              </div>
            </div>
          ) : (
            <div className="text-center py-12">
              <BookOpen className="h-16 w-16 mx-auto mb-4 text-muted-foreground" />
              <h3 className="text-xl font-semibold mb-2">
                No books yet
              </h3>
              <p className="text-muted-foreground mb-6">
                Get started by adding your first book to the library
              </p>
              
            </div>
          )
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
            {books.map((book) => (
              <BookCard
                key={book?.id}
                book={book}
                onViewDetails={onViewBook}
              />
            ))}
          </div>
        )}
      </div>
    </div>
  );
};