import { useState, useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { Book, BookFormData } from '@/types/book';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { useAppDispatch } from '@/hooks/redux';
import { addBook, updateBook } from '@/store/slices/booksSlice';
import { toast } from '@/hooks/use-toast';
import { useNavigate } from "react-router-dom";

interface BookFormProps {
  book?: Book | null;
  onSuccess?: () => void;
}

export const BookForm = ({ book, onSuccess }: BookFormProps) => {
  const dispatch = useAppDispatch();
  const [isSubmitting, setIsSubmitting] = useState(false);
  const navigate = useNavigate();

  const {
    register,
    handleSubmit,
    formState: { errors },
    reset,
    setValue,
  } = useForm<BookFormData>();

  useEffect(() => {
    if (book) {
      setValue('title', book.title);
      setValue('year_of_publication', Number(book.year_of_publication) || 0);
      setValue('isbn', book.isbn || '');
      setValue('description', book.description || '');
      setValue('genre', book.genre || '');
      setValue('pages', Number(book.pages) || 0);
      setValue('amount',  Number(book.amount) || 0);
      setValue('language', book.language || '');
      setValue('publisher', book.publisher || '');
    }
  }, [book, setValue]);

  const onSubmit = async (data: BookFormData) => {
    setIsSubmitting(true);
    try {
      // If book exists, pass the ID along so server knows it's an update
    let action;
    if (book) {
      // update flow
      action = updateBook({ id: book.id, data });
    } else {
      // add flow
      action = addBook(data);
    }

    console.log("Submitting data:", book ? { id: book.id, data } : data);

    await dispatch(action).unwrap();
      if (!book) reset(); // only clear when adding a new one
      onSuccess?.();
      navigate("/dashboard");
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to save book',
        variant: 'destructive',
      });
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        {/* Title */}
        <div className="space-y-2">
          <Label htmlFor="title">Title *</Label>
          <Input
            id="title"
            {...register('title', { required: 'Title is required' })}
            placeholder="Enter book title"
          />
          {errors.title && (
            <p className="text-sm text-destructive">{errors.title.message}</p>
          )}
        </div>

        {/* Year */}
        <div className="space-y-2">
          <Label htmlFor="yearOfPublication">Year of Publication *</Label>
          <Input
            id="yearOfPublication"
            type="number"
            {...register('year_of_publication', {
              required: 'Year is required',valueAsNumber: true,
              min: { value: 1000, message: 'Year must be after 1000' },
              max: { value: new Date().getFullYear(), message: 'Year cannot be in the future' },
            })}
            placeholder="e.g. 2023"
          />
          {errors.year_of_publication && (
            <p className="text-sm text-destructive">{errors.year_of_publication.message}</p>
          )}
        </div>

        {/* Genre */}
        <div className="space-y-2">
          <Label htmlFor="genre">Genre</Label>
          <Input id="genre" {...register('genre')} placeholder="e.g. Fiction, Non-fiction" />
        </div>

        {/* ISBN */}
        <div className="space-y-2">
          <Label htmlFor="isbn">ISBN</Label>
          <Input id="isbn" {...register('isbn')} placeholder="e.g. 978-0-123456-78-9" />
        </div>

        {/* Pages */}
        <div className="space-y-2">
          <Label htmlFor="pages">Pages</Label>
          <Input
            id="pages"
            type="number"
            {...register('pages', {valueAsNumber: true, min: { value: 1, message: 'Pages must be at least 1' } })}
            placeholder="e.g. 320"
          />
          {errors.pages && (
            <p className="text-sm text-destructive">{errors.pages.message}</p>
          )}
        </div>

        {/* Language */}
        <div className="space-y-2">
          <Label htmlFor="language">Language</Label>
          <Input id="language" {...register('language')} placeholder="e.g. English" />
        </div>

        {/* Publisher */}
        <div className="space-y-2">
          <Label htmlFor="publisher">Publisher</Label>
          <Input id="publisher" {...register('publisher')} placeholder="e.g. Penguin Books" />
        </div>
        {/* Amount */}
      <div className="space-y-2">
        <Label htmlFor="amount">Amount</Label>
        <Input
          id="amount"
          type="number"
          {...register('amount', { valueAsNumber: true, min: { value: 1, message: 'Amount must be at least 1' } })}
          placeholder="e.g. 10"
        />
        {errors.amount && (
          <p className="text-sm text-destructive">{errors.amount.message}</p>
        )}
      </div>
      </div>

      {/* Description */}
      <div className="space-y-2">
        <Label htmlFor="description">Description</Label>
        <Textarea
          id="description"
          {...register('description')}
          placeholder="Enter book description..."
          rows={4}
        />
      </div>

      {/* Button */}
      <div className="flex gap-3 justify-end pt-4">
        <Button
          type="submit"
          variant="gradient"
          disabled={isSubmitting}
          className="min-w-[120px]"
        >
          {isSubmitting ? 'Saving...' : book ? 'Update Book' : 'Add Book'}
        </Button>
      </div>
    </form>
  );
};