import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { useAppDispatch, useAppSelector } from '@/hooks/redux';
import { closeDeleteModal, deleteBook } from '@/store/slices/booksSlice';
import { toast } from '@/hooks/use-toast';
import { useState } from 'react';

export const DeleteBookModal = () => {
  const dispatch = useAppDispatch();
  const { isDeleteModalOpen, selectedBook } = useAppSelector((state) => state.books);
  const [isDeleting, setIsDeleting] = useState(false);

  const handleClose = () => {
    dispatch(closeDeleteModal());
  };

  const handleDelete = async () => {
    if (!selectedBook) return;
    
    setIsDeleting(true);
    try {
      await dispatch(deleteBook(selectedBook.id)).unwrap();
      toast({
        title: 'Success',
        description: 'Book deleted successfully!',
      });
      handleClose();
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to delete book',
        variant: 'destructive',
      });
    } finally {
      setIsDeleting(false);
    }
  };

  return (
    <AlertDialog open={isDeleteModalOpen} onOpenChange={handleClose}>
      <AlertDialogContent className="bg-gradient-card border-border">
        <AlertDialogHeader>
          <AlertDialogTitle className="text-xl font-bold">Delete Book</AlertDialogTitle>
          <AlertDialogDescription className="text-muted-foreground">
            Are you sure you want to delete "{selectedBook?.title}"? This action cannot be undone.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel disabled={isDeleting}>Cancel</AlertDialogCancel>
          <AlertDialogAction
            onClick={handleDelete}
            disabled={isDeleting}
            className="bg-destructive hover:bg-destructive/90 text-destructive-foreground"
          >
            {isDeleting ? 'Deleting...' : 'Delete'}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
};