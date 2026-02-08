import apiClient from './client';
import { Category, Product } from '@/types/models';

// Product list response with pagination
export interface ProductListResponse {
  data: Product[];
  page: number;
  page_size: number;
  total: number;
  total_pages: number;
}

// Product query parameters
export interface ProductQueryParams {
  category_id?: number;
  page?: number;
  page_size?: number;
}

/**
 * Get all categories
 */
export const getCategories = async (): Promise<Category[]> => {
  const response = await apiClient.get<Category[]>('/categories');
  return response.data;
};

/**
 * Get category by ID with optional products
 */
export const getCategoryById = async (id: number, includeProducts = false): Promise<Category> => {
  const response = await apiClient.get<Category>(`/categories/${id}`, {
    params: { include_products: includeProducts },
  });
  return response.data;
};

/**
 * Get products with optional filtering and pagination
 */
export const getProducts = async (params?: ProductQueryParams): Promise<ProductListResponse> => {
  const response = await apiClient.get<ProductListResponse>('/products', {
    params,
  });
  return response.data;
};

/**
 * Get product by ID
 */
export const getProductById = async (id: number): Promise<Product> => {
  const response = await apiClient.get<Product>(`/products/${id}`);
  return response.data;
};
