import { useNavigate, Link } from 'react-router-dom';
import { useEffect, useState, useRef } from 'react';
import { useAppDispatch, useAppSelector } from '@/hooks/redux';
import { fetchBooks } from '@/store/slices/booksSlice';
import { logoutUser } from '@/store/slices/authSlice';
import { Dashboard } from '@/components/Dashboard';
import { AddBookModal } from '@/components/modals/AddBookModal';
import { EditBookModal } from '@/components/modals/EditBookModal';
import { DeleteBookModal } from '@/components/modals/DeleteBookModal';
import { Button } from '@/components/ui/button';
import { Book } from '@/types/book';
import { User } from '@/types/auth';
import { Input } from '@/components/ui/input';
import { Select, SelectTrigger, SelectValue, SelectContent, SelectItem } from '@/components/ui/select';
import { BookOpen, ChevronLeft, ChevronRight, ChevronsLeft, ChevronsRight } from 'lucide-react';
import { setSearchQuery, setSortBy } from '@/store/slices/booksSlice';

const Index = () => {
  const navigate = useNavigate();
  const dispatch = useAppDispatch();
  const [currentUser, setCurrentUser] = useState<User | null>(null);

  const books = useAppSelector((state) => state.books); // Access books from Redux state
  const [currentPage, setCurrentPage] = useState(1);
  const itemsPerPage = 10; // Number of items per page
  const lastFetchKeyRef = useRef<string | null>(null);
  const location = window.location as unknown as { state?: { refresh?: boolean } };

  useEffect(() => {
    const booksLength = books?.books?.length ?? 0;
    const currentFilters = books?.searchQuery ?? { title: '', genre: '', language: '' };
     if (location.state?.refresh) {
    dispatch(fetchBooks({ page: currentPage, per_page: itemsPerPage, filters: currentFilters }));
      }
    const fetchKey = JSON.stringify({ filters: currentFilters, page: currentPage, per_page: itemsPerPage });

    // Avoid repeated fetches for the same empty result: only fetch when we haven't already fetched with the same params
    if (booksLength === 0 && !books.loading) {
      const last = lastFetchKeyRef.current;
      if (last !== fetchKey) {
        lastFetchKeyRef.current = fetchKey;
        dispatch(fetchBooks({ page: currentPage, per_page: itemsPerPage, filters: currentFilters }));
      }
    }

    // Check if user is logged in
    const user = localStorage.getItem("currentUser");
    if (user) {
      setCurrentUser(JSON.parse(user));
    }
  }, [dispatch, books, currentPage, itemsPerPage, location.state?.refresh]);

  const handleViewBook = (book: Book) => {
    navigate(`/book/${book.id}`);
  };

  const handleLogout = async () => {
    await dispatch(logoutUser());
    navigate("/");
  };

  const handleItemsPerPageChange = (event: React.ChangeEvent<HTMLSelectElement>) => {
    const newPerPage = parseInt(event.target.value, 10);
  dispatch(fetchBooks({ page: 1, per_page: newPerPage, filters: books.searchQuery })); // Reset to page 1 with new items per page
  };

  // Pagination logic
  const totalPages = books?.total_page ?? 1; // Use total_page from Redux state
  const paginatedBooks = books?.books ?? []; // Use books from Redux state

  const handlePageChange = (page: number) => {
    setCurrentPage(page);
    const perPage = books?.per_page ?? itemsPerPage;
    const filters = books?.searchQuery ?? { title: '', genre: '', language: '' };
    dispatch(fetchBooks({ page, per_page: perPage, filters })); // Fetch books for the selected page
  };


  return (
    <>
      <div className="flex justify-between items-center p-4 bg-background border-b">
        <div className="flex items-center gap-2">
          <BookOpen className="h-6 w-6 text-foreground" aria-hidden="true" />
          <span className="sr-only">Book Library</span>
        </div>
        <div className="flex items-center gap-4">
          {currentUser ? (
            <div className="flex items-center gap-4">
              <span className="text-sm text-muted-foreground">Welcome, {currentUser?.full_name}</span>
              <Button variant="outline" onClick={handleLogout}>
                Logout
              </Button>
            </div>
          ) : (
            <></>
          )}
        </div>
      </div>
      <Dashboard onViewBook={handleViewBook} books={paginatedBooks} />
      {/* Ultra-compact pagination row - all in one */}
      <div className="flex flex-col lg:flex-row items-center justify-between gap-4 px-4 py-3 bg-gradient-to-r from-background/80 to-background/60 border-t border-border/20 backdrop-blur-sm">
        {/* Left side - Items per page selector */}
        <div className="flex items-center gap-2 order-3 lg:order-1">
          <span className="text-sm font-medium text-muted-foreground">Items per page:</span>
          <Select
            value={books.per_page.toString()}
            onValueChange={(value) => dispatch(fetchBooks({ page: 1, per_page: parseInt(value, 10), filters: books.searchQuery }))}
          >
            <SelectTrigger className="w-14 h-7 text-sm font-medium">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {[5, 10, 20, 50].map((option) => (
                <SelectItem key={option} value={option.toString()}>
                  {option}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>

        {/* Center - Items info */}
        <div className="text-sm text-muted-foreground order-1 lg:order-2">
          Showing <span className="font-semibold text-foreground">{((currentPage - 1) * books.per_page) + 1}</span> to{' '}
          <span className="font-semibold text-foreground">{Math.min(currentPage * books.per_page, books.total_data)}</span> of{' '}
          <span className="font-semibold text-foreground">{books.total_data}</span>
        </div>

        {/* Right side - Pagination controls */}
        <div className="flex items-center gap-1 order-2 lg:order-3">
          {/* First page */}
          <Button
            variant="ghost"
            size="sm"
            onClick={() => dispatch(fetchBooks({ page: 1, per_page: books.per_page, filters: books.searchQuery }))}
            disabled={currentPage === 1}
            className="h-7 w-7 p-0 hover:bg-primary/10 disabled:opacity-30"
            aria-label="Go to first page"
          >
            <ChevronsLeft className="h-3 w-3" />
          </Button>

          {/* Previous page */}
          <Button
            variant="ghost"
            size="sm"
            onClick={() => dispatch(fetchBooks({ page: currentPage - 1, per_page: books.per_page, filters: books.searchQuery }))}
            disabled={currentPage === 1}
            className="h-7 w-7 p-0 hover:bg-primary/10 disabled:opacity-30"
            aria-label="Go to previous page"
          >
            <ChevronLeft className="h-3 w-3" />
          </Button>

          {/* Page numbers */}
          <div className="flex items-center gap-1 mx-1">
            {(() => {
              const delta = 1; // Reduced for more compact display
              const range = [];
              const rangeWithDots = [];

              for (let i = Math.max(2, currentPage - delta); i <= Math.min(totalPages - 1, currentPage + delta); i++) {
                range.push(i);
              }

              if (currentPage - delta > 2) {
                rangeWithDots.push(1, '...');
              } else {
                rangeWithDots.push(1);
              }

              rangeWithDots.push(...range);

              if (currentPage + delta < totalPages - 1) {
                rangeWithDots.push('...', totalPages);
              } else {
                rangeWithDots.push(totalPages);
              }

              return rangeWithDots.map((page, index) => {
                if (page === '...') {
                  return (
                    <span key={`ellipsis-${index}`} className="px-1 text-muted-foreground text-xs">
                      ...
                    </span>
                  );
                }

                const pageNumber = page as number;
                const isActive = pageNumber === currentPage;

                return (
                  <Button
                    key={pageNumber}
                    variant={isActive ? "default" : "ghost"}
                    size="sm"
                    onClick={() => handlePageChange(pageNumber)}
                    className={`h-7 w-7 p-0 text-xs font-medium transition-all duration-200 ${
                      isActive 
                        ? "bg-primary text-primary-foreground hover:bg-primary/90 shadow-sm" 
                        : "hover:bg-primary/10 hover:text-primary"
                    }`}
                    aria-label={`Go to page ${pageNumber}`}
                    aria-current={isActive ? "page" : undefined}
                  >
                    {pageNumber}
                  </Button>
                );
              });
            })()}
          </div>

          {/* Next page */}
          <Button
            variant="ghost"
            size="sm"
            onClick={() => dispatch(fetchBooks({ page: currentPage + 1, per_page: books.per_page, filters: books.searchQuery }))}
            disabled={currentPage === totalPages}
            className="h-7 w-7 p-0 hover:bg-primary/10 disabled:opacity-30"
            aria-label="Go to next page"
          >
            <ChevronRight className="h-3 w-3" />
          </Button>

          {/* Last page */}
          <Button
            variant="ghost"
            size="sm"
            onClick={() => dispatch(fetchBooks({ page: totalPages, per_page: books.per_page, filters: books.searchQuery }))}
            disabled={currentPage === totalPages}
            className="h-7 w-7 p-0 hover:bg-primary/10 disabled:opacity-30"
            aria-label="Go to last page"
          >
            <ChevronsRight className="h-3 w-3" />
          </Button>
        </div>
      </div>
      <AddBookModal />
      <EditBookModal />
      <DeleteBookModal />
    </>
  );
};

export default Index;
