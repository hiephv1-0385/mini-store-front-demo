'use client';

import { ShoppingCart } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { useCart } from '@/lib/cart/cart-context';
import Link from 'next/link';

export default function CartBadge() {
  const { summary } = useCart();

  return (
    <Link href="/storefront/cart">
      <Button variant="outline" size="sm" className="relative">
        <ShoppingCart className="h-5 w-5" />
        {summary && summary.item_count > 0 && (
          <span className="absolute -top-2 -right-2 bg-primary text-primary-foreground text-xs font-bold rounded-full h-5 w-5 flex items-center justify-center">
            {summary.item_count}
          </span>
        )}
      </Button>
    </Link>
  );
}
