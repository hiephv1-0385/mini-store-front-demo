import { CartProvider } from '@/lib/cart/cart-context';
import { ReactNode } from 'react';

export default function StorefrontLayout({ children }: { children: ReactNode }) {
  return <CartProvider>{children}</CartProvider>;
}
