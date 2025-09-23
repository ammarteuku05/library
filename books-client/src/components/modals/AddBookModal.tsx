import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { useAppDispatch, useAppSelector } from '@/hooks/redux';
import { closeAddModal } from '@/store/slices/booksSlice';
import { BookForm } from '@/components/BookForm';

export const AddBookModal = () => {
  const dispatch = useAppDispatch();
  const { isAddModalOpen } = useAppSelector((state) => state.books);

  const handleClose = () => {
    dispatch(closeAddModal());
  };

  return (
    <Dialog open={isAddModalOpen} onOpenChange={handleClose}>
      <DialogContent className="max-w-4xl max-h-[90vh] overflow-y-auto bg-gradient-card border-border">
        <DialogHeader>
          <DialogTitle className="text-2xl font-bold bg-gradient-primary bg-clip-text text-transparent">
            Add New Book
          </DialogTitle>
        </DialogHeader>
        <BookForm onSuccess={handleClose} />
      </DialogContent>
    </Dialog>
  );
};