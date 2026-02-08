import apiClient from './client';
import { Cart } from '@/types/models';

// Cart response with summary
export interface CartResponse {
  cart: Cart;
  summary: {
    item_count: number;
    subtotal: number;
  };
}

/**
 * Get user's cart
 */
export const getCart = async (): Promise<CartResponse> => {
  const response = await apiClient.get<CartResponse>('/cart');
  return response.data;
};

/**
 * Add item to cart
 */
export const addToCart = async (productId: number, quantity: number): Promise<CartResponse> => {
  const response = await apiClient.post<CartResponse>('/cart/items', {
    product_id: productId,
    quantity,
  });
  return response.data;
};

/**
 * Update cart item quantity
 */
export const updateCartItem = async (itemId: number, quantity: number): Promise<CartResponse> => {
  const response = await apiClient.put<CartResponse>(`/cart/items/${itemId}`, {
    quantity,
  });
  return response.data;
};

/**
 * Remove item from cart
 */
export const removeCartItem = async (itemId: number): Promise<CartResponse> => {
  const response = await apiClient.delete<CartResponse>(`/cart/items/${itemId}`);
  return response.data;
};

/**
 * Clear entire cart
 */
export const clearCart = async (): Promise<void> => {
  await apiClient.delete('/cart');
};
