import { useState } from 'react';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Card, CardContent } from '@/components/ui/card';
import { Book, ChevronLeft, ChevronRight, X } from 'lucide-react';
import { Book as BookType } from '@/types/book';

interface BookPreviewModalProps {
  book: BookType;
  isOpen: boolean;
  onClose: () => void;
}

export const BookPreviewModal = ({ book, isOpen, onClose }: BookPreviewModalProps) => {
  const [currentPage, setCurrentPage] = useState(1);
  const totalPages = 5; // Sample preview pages

  // Sample book content for preview
  const sampleContent = {
    1: {
      title: "Chapter 1: Introduction",
      content: `Welcome to "${book.title}" by ${book.author}. This groundbreaking work explores themes of human nature, society, and the complexities of modern life.

In this opening chapter, we are introduced to the main concepts that will be explored throughout the book. The author's masterful storytelling begins to unfold, drawing readers into a world that is both familiar and extraordinary.

The narrative style employed here demonstrates the author's deep understanding of character development and plot structure. Each sentence is carefully crafted to build tension and maintain reader engagement.

As we progress through this introduction, we begin to see the foundation being laid for the larger themes that will be explored in subsequent chapters...`
    },
    2: {
      title: "Chapter 2: The Journey Begins",
      content: `The second chapter takes us deeper into the story, where our protagonist faces their first major challenge. The author's vivid descriptions paint a picture that stays with the reader long after the page is turned.

Here we see the development of key relationships that will drive the narrative forward. The dialogue is sharp and authentic, revealing character motivations and internal conflicts.

The pacing in this chapter is particularly noteworthy, balancing action with moments of introspection. This creates a rhythm that keeps readers engaged while allowing for character development.

The themes introduced in the first chapter begin to take shape here, showing how the author weaves complex ideas into an accessible narrative...`
    },
    3: {
      title: "Chapter 3: Revelations",
      content: `In this pivotal chapter, major revelations come to light that change everything we thought we knew about the story. The author's skill in plot development is evident as seemingly unrelated elements begin to connect.

The character growth displayed here is remarkable, showing the author's understanding of human psychology and motivation. Each character feels authentic and three-dimensional.

The writing style adapts beautifully to the changing tone of the story, demonstrating versatility and mastery of the craft. The descriptions are rich without being overwhelming.

This chapter serves as a turning point in the narrative, setting up conflicts and resolutions that will carry us through the remainder of the book...`
    },
    4: {
      title: "Chapter 4: Deeper Understanding",
      content: `As we delve deeper into the story, the complexity of the themes becomes more apparent. The author skillfully balances multiple narrative threads, creating a rich tapestry of interconnected stories.

The emotional depth achieved in this chapter is particularly striking. Readers will find themselves deeply invested in the outcomes for each character, a testament to the author's character development skills.

The exploration of societal issues feels natural and unforced, woven seamlessly into the personal journeys of the characters. This integration of broader themes with individual stories is masterfully done.

The chapter builds to a crescendo that leaves readers eager to continue, demonstrating excellent pacing and narrative tension...`
    },
    5: {
      title: "Chapter 5: New Horizons",
      content: `The final preview chapter opens new possibilities and directions for the story. The author's vision becomes clearer as we see how the various elements introduced earlier begin to converge.

The writing here demonstrates maturity and confidence, with each word carefully chosen for maximum impact. The style has evolved naturally throughout the preview, showing growth and development.

This chapter hints at the greater journey to come, providing just enough information to intrigue without giving away the story's secrets. It's a perfect example of how to maintain reader interest.

The preview concludes with a sense of anticipation, leaving readers eager to discover what lies ahead in the complete work...`
    }
  };

  const currentContent = sampleContent[currentPage as keyof typeof sampleContent];

  const nextPage = () => {
    if (currentPage < totalPages) setCurrentPage(currentPage + 1);
  };

  const prevPage = () => {
    if (currentPage > 1) setCurrentPage(currentPage - 1);
  };

  return (
    <Dialog open={isOpen} onOpenChange={onClose}>
      <DialogContent className="max-w-4xl h-[80vh] flex flex-col">
        <DialogHeader className="flex-shrink-0">
          <DialogTitle className="flex items-center gap-2">
            <Book className="h-5 w-5" />
            Preview: {book.title}
          </DialogTitle>
        </DialogHeader>

        <div className="flex-1 flex flex-col gap-4">
          {/* Page Content */}
          <Card className="flex-1">
            <CardContent className="p-6 h-full">
              <ScrollArea className="h-full">
                <div className="space-y-4">
                  <h2 className="text-xl font-semibold text-primary">
                    {currentContent.title}
                  </h2>
                  <div className="prose prose-gray dark:prose-invert max-w-none">
                    <p className="text-muted-foreground leading-relaxed whitespace-pre-line">
                      {currentContent.content}
                    </p>
                  </div>
                </div>
              </ScrollArea>
            </CardContent>
          </Card>

          {/* Navigation Controls */}
          <div className="flex items-center justify-between bg-muted/30 rounded-lg p-4">
            <Button
              onClick={prevPage}
              disabled={currentPage === 1}
              variant="outline"
              size="sm"
              className="gap-2"
            >
              <ChevronLeft className="h-4 w-4" />
              Previous
            </Button>

            <div className="flex items-center gap-4">
              <span className="text-sm text-muted-foreground">
                Page {currentPage} of {totalPages}
              </span>
              <div className="flex gap-1">
                {Array.from({ length: totalPages }, (_, i) => (
                  <Button
                    key={i + 1}
                    onClick={() => setCurrentPage(i + 1)}
                    variant={currentPage === i + 1 ? "default" : "ghost"}
                    size="sm"
                    className="w-8 h-8 p-0"
                  >
                    {i + 1}
                  </Button>
                ))}
              </div>
            </div>

            <Button
              onClick={nextPage}
              disabled={currentPage === totalPages}
              variant="outline"
              size="sm"
              className="gap-2"
            >
              Next
              <ChevronRight className="h-4 w-4" />
            </Button>
          </div>

          {/* Preview Notice */}
          <div className="bg-muted/50 rounded-lg p-3 text-center">
            <p className="text-sm text-muted-foreground">
              This is a sample preview. The full book contains {book.pages || 'many more'} pages of content.
            </p>
          </div>
        </div>

        {/* Close Button */}
        <Button
          onClick={onClose}
          variant="outline"
          className="mt-4 gap-2"
        >
          <X className="h-4 w-4" />
          Close Preview
        </Button>
      </DialogContent>
    </Dialog>
  );
};