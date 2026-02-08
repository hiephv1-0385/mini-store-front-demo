'use client';

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { useCart } from '@/lib/cart/cart-context';
import { useRouter } from 'next/navigation';

export default function CartSummary() {
  const { summary } = useCart();
  const router = useRouter();

  const handleCheckout = () => {
    router.push('/storefront/checkout');
  };

  const formattedSubtotal = new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
  }).format(summary?.subtotal || 0);

  return (
    <Card className="sticky top-4">
      <CardHeader>
        <CardTitle>Order Summary</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="flex justify-between">
          <span className="text-gray-600">Items</span>
          <span className="font-semibold">{summary?.item_count || 0}</span>
        </div>
        <div className="flex justify-between">
          <span className="text-gray-600">Subtotal</span>
          <span className="font-semibold">{formattedSubtotal}</span>
        </div>
        <div className="border-t pt-4">
          <div className="flex justify-between text-lg font-bold">
            <span>Total</span>
            <span>{formattedSubtotal}</span>
          </div>
        </div>
        <Button
          className="w-full"
          size="lg"
          onClick={handleCheckout}
          disabled={!summary || summary.item_count === 0}
        >
          Proceed to Checkout
        </Button>
      </CardContent>
    </Card>
  );
}
