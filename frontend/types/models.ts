// Core data models matching backend entities

export interface User {
  id: number;
  email: string;
  name?: string;
  created_at: string;
  last_login_at?: string;
}

export interface Category {
  id: number;
  name: string;
  description?: string;
  image_url?: string;
  display_order: number;
  created_at: string;
  updated_at: string;
  products?: Product[];
}

export interface Product {
  id: number;
  name: string;
  description: string;
  price: number;
  image_url?: string;
  category_id: number;
  category?: Category;
  created_at: string;
  updated_at: string;
}

export interface Cart {
  id: number;
  user_id: number;
  updated_at: string;
  items: CartItem[];
}

export interface CartItem {
  id: number;
  cart_id: number;
  product_id: number;
  product_name: string;
  price: number;
  quantity: number;
  line_total: number;
  created_at: string;
}

export interface Order {
  id: number;
  order_number: string;
  user_id: number;
  customer_name: string;
  customer_email: string;
  shipping_address: string;
  total_amount: number;
  payment_status: string;
  created_at: string;
  items?: OrderItem[];
}

export interface OrderItem {
  id: number;
  order_id: number;
  product_id: number;
  product_name: string;
  price: number;
  quantity: number;
  line_total: number;
  created_at: string;
}
