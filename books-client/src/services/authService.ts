import { apiService, ApiResponse } from './api';

// Auth-related types
export interface LoginRequest {
  email: string;
  password: string;
}

export interface RegisterRequest {
  name: string;
  email: string;
  password: string;
  confirmPassword: string;
}

export interface User {
  id: string;
  email: string;
  full_name: string;
  role: string;
}

export interface LoginResponse {
  token: string;
  user: User;
}

// Auth service functions
export const authService = {
  // Login user
  async login(credentials: LoginRequest): Promise<ApiResponse<string>> {
    return apiService.post<string>('/user-api/login', credentials);
  },

  // Register user (if you have this endpoint)
  async register(userData: RegisterRequest): Promise<ApiResponse<User>> {
    return apiService.post<User>('/user-api/register', userData);
  },

  // Get current user profile
  async getCurrentUser(): Promise<ApiResponse<User>> {
    return apiService.get<User>('/user-api/profile');
  },

  // Logout (if you have this endpoint)
  async logout(): Promise<ApiResponse<void>> {
    return apiService.post<void>('/user-api/logout');
  },

  // Refresh token (if you have this endpoint)
  async refreshToken(): Promise<ApiResponse<string>> {
    return apiService.post<string>('/user-api/refresh');
  },
};

// Utility functions for token management
export const tokenUtils = {
  // Store token in localStorage
  setToken(token: string): void {
    localStorage.setItem('authToken', token);
  },

  // Get token from localStorage
  getToken(): string | null {
    return localStorage.getItem('authToken');
  },

  // Remove token from localStorage
  removeToken(): void {
    localStorage.removeItem('authToken');
  },

  // Decode JWT token (basic decode without verification)
  decodeToken(token: string): unknown {
    try {
      const payload = token.split('.')[1];
      return JSON.parse(atob(payload));
    } catch (error) {
      console.error('Error decoding token:', error);
      return null;
    }
  },

  // Check if token is expired
  isTokenExpired(token: string): boolean {
    try {
      const decoded = this.decodeToken(token);
      if (!decoded || !decoded.exp) return true;
      
      const currentTime = Date.now() / 1000;
      return decoded.exp < currentTime;
    } catch (error) {
      return true;
    }
  },

  // Get user info from token
  getUserFromToken(token: string): User | null {
    try {
      const decoded = this.decodeToken(token);
      if (!decoded) return null;

      return {
        id: decoded.id,
        email: decoded.email,
        full_name: decoded.full_name,
        role: decoded.role,
      };
    } catch (error) {
      console.error('Error getting user from token:', error);
      return null;
    }
  },
};
