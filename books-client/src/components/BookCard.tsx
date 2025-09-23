import { Book } from '@/types/book';
import { Card, CardContent, CardFooter, CardHeader } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Edit, Trash2, Eye, Calendar, User, Hash } from 'lucide-react';
import { useAppDispatch, useAppSelector } from '@/hooks/redux';
import { openEditModal, openDeleteModal } from '@/store/slices/booksSlice';

interface BookCardProps {
  book: Book;
  onViewDetails: (book: Book) => void;
}

export const BookCard = ({ book, onViewDetails }: BookCardProps) => {
  const dispatch = useAppDispatch();
  const { user: currentUser } = useAppSelector((state) => state.auth);

  const handleEdit = () => {
    dispatch(openEditModal(book));
  };

  const handleDelete = () => {
    dispatch(openDeleteModal(book));
  };

  return (
    <Card className="group hover:shadow-elegant transition-all duration-300 transform hover:scale-105 bg-gradient-card border-border/50">
      <CardHeader className="pb-3">
        <div className="flex justify-between items-start gap-2">
          <h3 className="font-semibold text-lg leading-tight line-clamp-2 text-foreground group-hover:text-primary transition-colors">
            {book.title}
          </h3>
          {book.genre && (
            <Badge variant="secondary" className="shrink-0 text-xs">
              {book.genre}
            </Badge>
          )}
        </div>
        <div className="flex items-center gap-2 text-muted-foreground">
          <User className="h-4 w-4" />
          <span className="text-sm font-medium">{book.publisher}</span>
        </div>
      </CardHeader>
      
      <CardContent className="pb-3">
        <div className="space-y-2">
          <div className="flex items-center gap-2 text-muted-foreground">
            <Calendar className="h-4 w-4" />
            <span className="text-sm">{book.year_of_publication}</span>
          </div>
          
          {book.isbn && (
            <div className="flex items-center gap-2 text-muted-foreground">
              <Hash className="h-4 w-4" />
              <span className="text-xs font-mono">{book.isbn}</span>
            </div>
          )}
          
          {book.description && (
            <p className="text-sm text-muted-foreground line-clamp-3 mt-2">
              {book.description}
            </p>
          )}
        </div>
      </CardContent>
      
      <CardFooter className="pt-3 border-t border-border/50">
        <div className="flex gap-2 w-full">
          <Button
            variant="ghost"
            size="sm"
            onClick={() => onViewDetails(book)}
            className="flex-1"
          >
            <Eye className="h-4 w-4" />
            View
          </Button>
          {currentUser?.role === 'admin' && (
            <>
              <Button
                variant="ghost"
                size="sm"
                onClick={handleEdit}
                className="flex-1"
              >
                <Edit className="h-4 w-4" />
                Edit
              </Button>
              <Button
                variant="ghost"
                size="sm"
                onClick={handleDelete}
                className="flex-1 text-destructive hover:text-destructive"
              >
                <Trash2 className="h-4 w-4" />
                Delete
              </Button>
            </>
          )}
        </div>
      </CardFooter>
    </Card>
  );
};