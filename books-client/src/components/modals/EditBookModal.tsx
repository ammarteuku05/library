import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { useAppDispatch, useAppSelector } from '@/hooks/redux';
import { closeEditModal } from '@/store/slices/booksSlice';
import { BookForm } from '@/components/BookForm';

export const EditBookModal = () => {
  const dispatch = useAppDispatch();
  const { isEditModalOpen, selectedBook } = useAppSelector((state) => state.books);

  const handleClose = () => {
    dispatch(closeEditModal());
  };

  return (
    <Dialog open={isEditModalOpen} onOpenChange={handleClose}>
      <DialogContent className="max-w-4xl max-h-[90vh] overflow-y-auto bg-gradient-card border-border">
        <DialogHeader>
          <DialogTitle className="text-2xl font-bold bg-gradient-primary bg-clip-text text-transparent">
            Edit Book
          </DialogTitle>
        </DialogHeader>
        <BookForm book={selectedBook} onSuccess={handleClose} />
      </DialogContent>
    </Dialog>
  );
};