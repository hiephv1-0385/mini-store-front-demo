import { Category } from '@/types/models';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import Link from 'next/link';
import Image from 'next/image';

interface CategoryListProps {
  categories: Category[];
}

export default function CategoryList({ categories }: CategoryListProps) {
  return (
    <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
      {categories.map((category) => (
        <Link key={category.id} href={`/storefront/categories/${category.id}`}>
          <Card className="h-full hover:shadow-lg transition-shadow cursor-pointer overflow-hidden">
            {category.image_url && (
              <div className="relative w-full h-48 bg-gray-100">
                <Image
                  src={category.image_url}
                  alt={category.name}
                  fill
                  className="object-cover"
                  sizes="(max-width: 768px) 100vw, (max-width: 1200px) 50vw, 33vw"
                />
              </div>
            )}
            <CardHeader>
              <CardTitle>{category.name}</CardTitle>
            </CardHeader>
            {category.description && (
              <CardContent>
                <p className="text-gray-600">{category.description}</p>
              </CardContent>
            )}
          </Card>
        </Link>
      ))}
    </div>
  );
}
