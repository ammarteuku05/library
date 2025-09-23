import { useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useAppSelector } from '@/hooks/redux';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Separator } from '@/components/ui/separator';
import { ArrowLeft, Calendar, User, Hash, BookOpen, Globe, Building, Eye } from 'lucide-react';

export const BookDetails = () => {
  const [isPreviewOpen, setIsPreviewOpen] = useState(false);
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { books } = useAppSelector((state) => state.books);
  
  const book = books.find((b) => b.id === id);

  if (!book) {
    return (
      <div className="min-h-screen bg-gradient-hero flex items-center justify-center">
        <div className="text-center">
          <BookOpen className="h-16 w-16 mx-auto mb-4 text-muted-foreground" />
          <h2 className="text-2xl font-bold mb-2">Book Not Found</h2>
          <p className="text-muted-foreground mb-6">The book you're looking for doesn't exist.</p>
          <Button onClick={() => navigate('/')} variant="gradient">
            <ArrowLeft className="h-4 w-4" />
            Back to Library
          </Button>
        </div>
      </div>
    );
  }


  return (
    <div className="min-h-screen bg-gradient-hero">
      {/* Header */}
      <div className="border-b border-border/20 bg-background/5 backdrop-blur-sm">
        <div className="container mx-auto px-4 py-6">
          <div className="flex items-center justify-between">
            <Button
              onClick={() => navigate('/')}
              variant="ghost"
              className="gap-2"
            >
              <ArrowLeft className="h-4 w-4" />
              Back to Library
            </Button>
          </div>
        </div>
      </div>

      {/* Book Details */}
      <div className="container mx-auto px-4 py-8">
        <Card className="max-w-4xl mx-auto bg-gradient-card border-border/50 shadow-elegant">
          <CardHeader className="pb-6">
            <div className="flex flex-col lg:flex-row lg:items-start gap-6">
              <div className="flex-1">
                <div className="flex items-start justify-between gap-4 mb-4">
                  <h1 className="text-3xl font-bold leading-tight">{book.title}</h1>
                  {book.genre && (
                    <Badge variant="secondary" className="shrink-0">
                      {book.genre}
                    </Badge>
                  )}
                </div>
                
                <div className="flex items-center gap-2 text-lg text-muted-foreground mb-4">
                  <User className="h-5 w-5" />
                  <span className="font-medium">by {book.publisher}</span>
                </div>

                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div className="flex items-center gap-2 text-muted-foreground">
                    <Calendar className="h-4 w-4" />
                    <span>Published: {book.year_of_publication}</span>
                  </div>
                  
                  {book.pages && (
                    <div className="flex items-center gap-2 text-muted-foreground">
                      <BookOpen className="h-4 w-4" />
                      <span>{book.pages} pages</span>
                    </div>
                  )}
                  
                  {book.language && (
                    <div className="flex items-center gap-2 text-muted-foreground">
                      <Globe className="h-4 w-4" />
                      <span>{book.language}</span>
                    </div>
                  )}
                  
                  {book.publisher && (
                    <div className="flex items-center gap-2 text-muted-foreground">
                      <Building className="h-4 w-4" />
                      <span>{book.publisher}</span>
                    </div>
                  )}
                </div>

                {book.isbn && (
                  <div className="mt-4 p-3 bg-muted/50 rounded-lg">
                    <div className="flex items-center gap-2 text-sm text-muted-foreground">
                      <Hash className="h-4 w-4" />
                      <span className="font-mono">ISBN: {book.isbn}</span>
                    </div>
                  </div>
                )}
              </div>
            </div>
          </CardHeader>

          <CardContent>
            {book.description && (
              <>
                <Separator className="mb-6" />
                <div>
                  <h2 className="text-xl font-semibold mb-3">Description</h2>
                  <p className="text-muted-foreground leading-relaxed whitespace-pre-wrap">
                    {book.description}
                  </p>
                </div>
              </>
            )}

            <Separator className="my-6" />
            
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-sm text-muted-foreground">
              <div>
                <span className="font-medium">Added:</span>{' '}
                {new Date(book.created_at)
                    .toLocaleDateString("en-GB")
                    .replace(/\//g, "-")}
              </div>
              <div>
                <span className="font-medium">Last updated:</span>{' '}
                {new Date(book.created_at)
                    .toLocaleDateString("en-GB")
                    .replace(/\//g, "-")}
              </div>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
};