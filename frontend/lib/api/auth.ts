import apiClient from './client';
import { AuthResponse, LoginRequest, RegisterRequest } from '@/types/auth';

/**
 * Register a new user
 */
export async function registerUser(data: RegisterRequest): Promise<AuthResponse> {
  const response = await apiClient.post<AuthResponse>('/auth/register', data);
  return response.data;
}

/**
 * Login with email and password
 */
export async function loginUser(data: LoginRequest): Promise<AuthResponse> {
  const response = await apiClient.post<AuthResponse>('/auth/login', data);
  return response.data;
}

/**
 * Logout (client-side token removal)
 */
export async function logoutUser(): Promise<void> {
  await apiClient.post('/auth/logout');
}

/**
 * Get current authenticated user
 */
export async function getCurrentUser(): Promise<{ id: number }> {
  const response = await apiClient.get<{ id: number }>('/auth/me');
  return response.data;
}
