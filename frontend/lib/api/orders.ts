import apiClient from './client';
import { Order } from '@/types/models';

// Create order request
export interface CreateOrderRequest {
  customer_name: string;
  customer_email: string;
  shipping_address: string;
}

/**
 * Create a new order from cart
 */
export const createOrder = async (data: CreateOrderRequest): Promise<Order> => {
  const response = await apiClient.post<Order>('/orders', data);
  return response.data;
};

/**
 * Get order by ID
 */
export const getOrderById = async (id: number): Promise<Order> => {
  const response = await apiClient.get<Order>(`/orders/${id}`);
  return response.data;
};

/**
 * Get order by order number
 */
export const getOrderByNumber = async (orderNumber: string): Promise<Order> => {
  const response = await apiClient.get<Order>(`/orders/by-number/${orderNumber}`);
  return response.data;
};

/**
 * Get all orders for current user
 */
export const getUserOrders = async (): Promise<Order[]> => {
  const response = await apiClient.get<Order[]>('/orders');
  return response.data;
};
