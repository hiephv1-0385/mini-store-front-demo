'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/lib/auth/auth-context';
import { useCart } from '@/lib/cart/cart-context';
import { Category, Product } from '@/types/models';
import { getCategories, getProducts } from '@/lib/api/products';
import CategoryList from '@/components/products/category-list';
import ProductGrid from '@/components/products/product-grid';
import StorefrontHeader from '@/components/storefront/storefront-header';

export default function StorefrontHome() {
  const { user, isAuthenticated } = useAuth();
  const { addItem } = useCart();
  const router = useRouter();
  const [categories, setCategories] = useState<Category[]>([]);
  const [featuredProducts, setFeaturedProducts] = useState<Product[]>([]);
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
        const [categoriesData, productsData] = await Promise.all([
          getCategories(),
          getProducts({ page: 1, page_size: 8 }),
        ]);
        setCategories(categoriesData);
        setFeaturedProducts(productsData.data);
      } catch (err) {
        const message = err instanceof Error ? err.message : 'Failed to load data';
        setError(message);
      } finally {
        setIsLoading(false);
      }
    };

    fetchData();
  }, [isAuthenticated, router]);

  const handleAddToCart = async (product: Product) => {
    try {
      await addItem(product.id, 1);
      // Show success feedback (could use toast notification)
      alert(`Added ${product.name} to cart!`);
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to add item to cart';
      alert(message);
    }
  };

  if (isLoading) {
    return (
      <div className="flex items-center justify-center min-h-screen">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-gray-900"></div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="container mx-auto px-4 py-8">
        <div className="bg-red-50 text-red-600 p-4 rounded-lg">{error}</div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-50">
      <StorefrontHeader />

      {/* Main Content */}
      <main className="container mx-auto px-4 py-8">
        {/* Welcome Section */}
        <section className="mb-12">
          <h2 className="text-3xl font-bold mb-2">Welcome back, {user?.email}!</h2>
          <p className="text-gray-600">Browse our products and start shopping</p>
        </section>

        {/* Categories Section */}
        <section className="mb-12">
          <h2 className="text-2xl font-bold mb-6">Shop by Category</h2>
          <CategoryList categories={categories} />
        </section>

        {/* Featured Products Section */}
        <section>
          <h2 className="text-2xl font-bold mb-6">Featured Products</h2>
          <ProductGrid products={featuredProducts} onAddToCart={handleAddToCart} />
        </section>
      </main>
    </div>
  );
}
