import { ApiError } from '@/types/api';

/**
 * Handles API errors and returns user-friendly error messages
 */
export function handleApiError(error: unknown): string {
  if (isApiError(error)) {
    // Use the message field if available, otherwise use error field
    return error.message || error.error || 'An unexpected error occurred';
  }

  if (error instanceof Error) {
    return error.message;
  }

  return 'An unexpected error occurred';
}

/**
 * Type guard to check if error is an ApiError
 */
export function isApiError(error: unknown): error is ApiError {
  return typeof error === 'object' && error !== null && 'error' in error && 'code' in error;
}

/**
 * Extracts error message for display in UI
 */
export function getErrorMessage(error: unknown): string {
  if (isApiError(error)) {
    // For validation errors, try to extract field-specific messages
    if (error.code === 400 && error.message) {
      return error.message;
    }

    // For authentication errors
    if (error.code === 401) {
      return 'Authentication required. Please log in.';
    }

    // For forbidden errors
    if (error.code === 403) {
      return 'You do not have permission to perform this action.';
    }

    // For not found errors
    if (error.code === 404) {
      return 'The requested resource was not found.';
    }

    // For server errors
    if (error.code >= 500) {
      return 'A server error occurred. Please try again later.';
    }

    return error.message || error.error;
  }

  return 'An unexpected error occurred. Please try again.';
}

/**
 * Extracts error message from axios error response
 */
export function extractAxiosErrorMessage(error: unknown, defaultMessage: string): string {
  if (typeof error === 'object' && error !== null && 'response' in error) {
    const axiosError = error as { response?: { data?: { error?: string } } };
    return axiosError.response?.data?.error || defaultMessage;
  }
  return defaultMessage;
}
