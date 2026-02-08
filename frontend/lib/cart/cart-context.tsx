'use client';

import React, { createContext, useContext, useState, useEffect, ReactNode } from 'react';
import { Cart } from '@/types/models';
import * as cartApi from '@/lib/api/cart';
import { extractAxiosErrorMessage } from '@/lib/api/error-handler';

interface CartSummary {
  item_count: number;
  subtotal: number;
}

interface CartContextType {
  cart: Cart | null;
  summary: CartSummary | null;
  isLoading: boolean;
  addItem: (productId: number, quantity: number) => Promise<void>;
  updateItem: (itemId: number, quantity: number) => Promise<void>;
  removeItem: (itemId: number) => Promise<void>;
  clearCart: () => Promise<void>;
  refreshCart: () => Promise<void>;
}

const CartContext = createContext<CartContextType | undefined>(undefined);

interface CartProviderProps {
  children: ReactNode;
}

export function CartProvider({ children }: CartProviderProps) {
  const [cart, setCart] = useState<Cart | null>(null);
  const [summary, setSummary] = useState<CartSummary | null>(null);
  const [isLoading, setIsLoading] = useState(false);

  // Load cart on mount
  const refreshCart = async () => {
    try {
      setIsLoading(true);
      const response = await cartApi.getCart();
      setCart(response.cart);
      setSummary(response.summary);
    } catch (error) {
      console.error('Failed to load cart:', error);
      // Don't throw error, just set empty cart
      setCart(null);
      setSummary(null);
    } finally {
      setIsLoading(false);
    }
  };

  useEffect(() => {
    refreshCart();
  }, []);

  const addItem = async (productId: number, quantity: number) => {
    try {
      setIsLoading(true);
      const response = await cartApi.addToCart(productId, quantity);
      setCart(response.cart);
      setSummary(response.summary);
    } catch (error) {
      throw new Error(extractAxiosErrorMessage(error, 'Failed to add item to cart'));
    } finally {
      setIsLoading(false);
    }
  };

  const updateItem = async (itemId: number, quantity: number) => {
    try {
      setIsLoading(true);
      const response = await cartApi.updateCartItem(itemId, quantity);
      setCart(response.cart);
      setSummary(response.summary);
    } catch (error) {
      throw new Error(extractAxiosErrorMessage(error, 'Failed to update cart item'));
    } finally {
      setIsLoading(false);
    }
  };

  const removeItem = async (itemId: number) => {
    try {
      setIsLoading(true);
      const response = await cartApi.removeCartItem(itemId);
      setCart(response.cart);
      setSummary(response.summary);
    } catch (error) {
      throw new Error(extractAxiosErrorMessage(error, 'Failed to remove item from cart'));
    } finally {
      setIsLoading(false);
    }
  };

  const clearCart = async () => {
    try {
      setIsLoading(true);
      await cartApi.clearCart();
      setCart(null);
      setSummary({ item_count: 0, subtotal: 0 });
    } catch (error) {
      throw new Error(extractAxiosErrorMessage(error, 'Failed to clear cart'));
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <CartContext.Provider
      value={{
        cart,
        summary,
        isLoading,
        addItem,
        updateItem,
        removeItem,
        clearCart,
        refreshCart,
      }}
    >
      {children}
    </CartContext.Provider>
  );
}

export function useCart() {
  const context = useContext(CartContext);
  if (context === undefined) {
    throw new Error('useCart must be used within a CartProvider');
  }
  return context;
}
