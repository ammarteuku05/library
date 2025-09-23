import React from 'react';
import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/react';
import { Select, SelectTrigger, SelectValue, SelectContent, SelectItem } from '@/components/ui/select';

describe('Select regression', () => {
  it('renders a Select with SelectItem inside SelectContent without throwing', () => {
    const App = () => (
      <Select value="one">
        <SelectTrigger>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="one">One</SelectItem>
          <SelectItem value="two">Two</SelectItem>
        </SelectContent>
      </Select>
    );

    const { container } = render(<App />);
    expect(container).toBeTruthy();
  });
});
