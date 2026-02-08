'use client';

import { useEffect, useState } from 'react';
import { useParams, useRouter } from 'next/navigation';
import { useAuth } from '@/lib/auth/auth-context';
import { useCart } from '@/lib/cart/cart-context';
import { Product } from '@/types/models';
import { getProductById } from '@/lib/api/products';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { ArrowLeft, ShoppingCart } from 'lucide-react';
import Link from 'next/link';
import Image from 'next/image';
import StorefrontHeader from '@/components/storefront/storefront-header';

export default function ProductPage() {
  const { id } = useParams();
  const { isAuthenticated } = useAuth();
  const { addItem } = useCart();
  const router = useRouter();
  const [product, setProduct] = useState<Product | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!isAuthenticated) {
      router.push('/login');
      return;
    }

    const fetchData = async () => {
      try {
        setIsLoading(true);
        const productData = await getProductById(Number(id));
        setProduct(productData);
      } catch (err) {
        const message = err instanceof Error ? err.message : 'Failed to load product';
        setError(message);
      } finally {
        setIsLoading(false);
      }
    };

    fetchData();
  }, [id, isAuthenticated, router]);

  const handleAddToCart = async () => {
    if (!product) return;
    try {
      await addItem(product.id, 1);
      alert(`Added ${product.name} to cart!`);
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to add item to cart';
      alert(message);
    }
  };

  const formattedPrice = product ? new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
  }).format(product.price) : '';

  return (
    <div className="min-h-screen bg-gray-50">
      <StorefrontHeader />
      <div className="container mx-auto px-4 py-8">
        {isLoading && (
          <div className="flex items-center justify-center min-h-[60vh]">
            <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-gray-900"></div>
          </div>
        )}

        {!isLoading && (error || !product) && (
          <div className="bg-red-50 text-red-600 p-4 rounded-lg">
            {error || 'Product not found'}
          </div>
        )}

        {!isLoading && product && (<>
        {/* Back Button */}
        <Link href="/storefront">
          <Button variant="ghost" className="mb-6">
            <ArrowLeft className="mr-2 h-4 w-4" />
            Back to Products
          </Button>
        </Link>

        {/* Product Detail Card */}
        <Card>
          <CardContent className="p-6">
            <div className="grid md:grid-cols-2 gap-8">
              {/* Product Image */}
              <div className="relative w-full h-96 bg-gray-100 rounded-lg overflow-hidden">
                {product.image_url ? (
                  <Image
                    src={product.image_url}
                    alt={product.name}
                    fill
                    className="object-cover"
                    sizes="(max-width: 768px) 100vw, 50vw"
                  />
                ) : (
                  <div className="w-full h-full flex items-center justify-center text-gray-400">
                    No Image Available
                  </div>
                )}
              </div>

              {/* Product Info */}
              <div className="flex flex-col">
                <div className="mb-4">
                  {product.category && (
                    <Link
                      href={`/storefront/categories/${product.category.id}`}
                      className="text-sm text-primary hover:underline"
                    >
                      {product.category.name}
                    </Link>
                  )}
                </div>
                
                <h1 className="text-3xl font-bold mb-4">{product.name}</h1>
                
                <p className="text-4xl font-bold text-primary mb-6">
                  {formattedPrice}
                </p>

                {product.description && (
                  <div className="mb-6">
                    <h2 className="text-xl font-semibold mb-2">Description</h2>
                    <p className="text-gray-600 whitespace-pre-wrap">
                      {product.description}
                    </p>
                  </div>
                )}



                <Button
                  size="lg"
                  onClick={handleAddToCart}
                  className="w-full md:w-auto"
                >
                  <ShoppingCart className="mr-2 h-5 w-5" />
                  Add to Cart
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>
        </>
        )}
      </div>
    </div>
  );
}
