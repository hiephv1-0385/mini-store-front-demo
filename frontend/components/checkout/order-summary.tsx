'use client';

import { useCart } from '@/lib/cart/cart-context';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

export default function OrderSummary() {
  const { cart, summary } = useCart();

  const formattedSubtotal = new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
  }).format(summary?.subtotal || 0);

  if (!cart || !cart.items || cart.items.length === 0) {
    return (
      <Card>
        <CardHeader>
          <CardTitle>Order Summary</CardTitle>
        </CardHeader>
        <CardContent>
          <p className="text-gray-500">No items in cart</p>
        </CardContent>
      </Card>
    );
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Order Summary</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="space-y-2">
          {cart.items.map((item) => (
            <div key={item.id} className="flex justify-between text-sm">
              <span className="text-gray-600">
                {item.product_name} × {item.quantity}
              </span>
              <span className="font-medium">
                {new Intl.NumberFormat('en-US', {
                  style: 'currency',
                  currency: 'USD',
                }).format(item.line_total)}
              </span>
            </div>
          ))}
        </div>

        <div className="border-t pt-4">
          <div className="flex justify-between">
            <span className="text-gray-600">Subtotal</span>
            <span className="font-semibold">{formattedSubtotal}</span>
          </div>
          <div className="flex justify-between mt-2">
            <span className="text-gray-600">Shipping</span>
            <span className="font-semibold">Free</span>
          </div>
        </div>

        <div className="border-t pt-4">
          <div className="flex justify-between text-lg font-bold">
            <span>Total</span>
            <span>{formattedSubtotal}</span>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}
