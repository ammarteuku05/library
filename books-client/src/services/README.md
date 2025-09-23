# API Services Architecture

This directory contains the standardized API service layer for the application, built with Redux Toolkit and TypeScript.

## Structure

```
src/services/
├── api.ts              # Base API service with HTTP methods
├── authService.ts      # Authentication service
├── booksService.ts     # Books service
└── README.md          # This file
```

## Base API Service (`api.ts`)

The base API service provides:
- Centralized HTTP request handling
- Automatic JWT token injection
- Standardized error handling
- TypeScript support for responses

### Usage

```typescript
import { apiService } from '@/services/api';

// GET request
const response = await apiService.get<User[]>('/users');

// POST request
const response = await apiService.post<User>('/users', userData);

// PUT request
const response = await apiService.put<User>('/users/123', userData);

// DELETE request
const response = await apiService.delete('/users/123');
```

## Service Pattern

Each service follows this pattern:

1. **Service Functions**: Individual functions for each API endpoint
2. **TypeScript Types**: Proper typing for requests and responses
3. **Error Handling**: Consistent error handling across all services
4. **Redux Integration**: Async thunks in slices use these services

### Example Service

```typescript
// services/exampleService.ts
import { apiService, ApiResponse } from './api';

export interface ExampleData {
  id: string;
  name: string;
}

export const exampleService = {
  async getExamples(): Promise<ApiResponse<ExampleData[]>> {
    return apiService.get<ExampleData[]>('/examples');
  },

  async createExample(data: Omit<ExampleData, 'id'>): Promise<ApiResponse<ExampleData>> {
    return apiService.post<ExampleData>('/examples', data);
  },
};
```

## Redux Integration

Services are integrated with Redux through async thunks:

```typescript
// store/slices/exampleSlice.ts
import { createAsyncThunk } from '@reduxjs/toolkit';
import { exampleService } from '@/services/exampleService';

export const fetchExamples = createAsyncThunk(
  'examples/fetchExamples',
  async (_, { rejectWithValue }) => {
    try {
      const response = await exampleService.getExamples();
      if (response.code === 200) {
        return response.data;
      } else {
        throw new Error(response.message || 'Failed to fetch examples');
      }
    } catch (error) {
      return rejectWithValue(
        error instanceof Error ? error.message : 'Failed to fetch examples'
      );
    }
  }
);
```

## Authentication

The auth service handles:
- Login/logout
- Token management
- User profile operations
- Automatic token injection in requests

### Token Management

```typescript
import { tokenUtils } from '@/services/authService';

// Store token
tokenUtils.setToken(token);

// Get token
const token = tokenUtils.getToken();

// Remove token
tokenUtils.removeToken();

// Decode token
const user = tokenUtils.getUserFromToken(token);
```

## Error Handling

All services use consistent error handling:

1. **API Errors**: Thrown as Error objects with meaningful messages
2. **Network Errors**: Caught and re-thrown with context
3. **Redux Integration**: Errors are passed to Redux state via `rejectWithValue`

## Configuration

The base URL and other configurations can be modified in `api.ts`:

```typescript
const API_BASE_URL = 'http://localhost:3000/v1';
```

## Best Practices

1. **Consistent Naming**: Use descriptive function names (get, create, update, delete)
2. **Type Safety**: Always define TypeScript interfaces for requests and responses
3. **Error Handling**: Always handle errors gracefully with meaningful messages
4. **Fallback Behavior**: Consider fallback behavior when APIs are unavailable
5. **Token Management**: Use the centralized token utilities for auth operations

## Adding New Services

To add a new service:

1. Create a new service file in this directory
2. Define TypeScript interfaces for your data
3. Implement service functions using the base `apiService`
4. Create corresponding Redux slice with async thunks
5. Add the slice to the store configuration
6. Use the service in your components via Redux hooks
