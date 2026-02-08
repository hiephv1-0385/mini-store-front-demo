'use client';

import Link from 'next/link';
import { ShoppingBag } from 'lucide-react';
import { LogoutButton } from '@/components/auth/logout-button';
import CartBadge from '@/components/cart/cart-badge';

export default function StorefrontHeader() {
  return (
    <header className="bg-white shadow-sm sticky top-0 z-10">
      <div className="container mx-auto px-4 py-4 flex justify-between items-center">
        <Link href="/storefront" className="flex items-center gap-2 hover:opacity-80 transition-opacity">
          <ShoppingBag className="h-8 w-8 text-blue-600" />
          <h1 className="text-2xl font-bold bg-gradient-to-r from-blue-600 to-purple-600 bg-clip-text text-transparent">
            Mini Storefront
          </h1>
        </Link>
        <div className="flex gap-2">
          <CartBadge />
          <LogoutButton />
        </div>
      </div>
    </header>
  );
}
