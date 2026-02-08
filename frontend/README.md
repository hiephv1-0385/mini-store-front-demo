# Mini Storefront Frontend

Next.js-based frontend for the Mini Storefront e-commerce application.

## Tech Stack

- **Framework**: Next.js 14 with App Router
- **Language**: TypeScript 5.3
- **UI Library**: React 18
- **Styling**: Tailwind CSS 3.4
- **Components**: shadcn/ui
- **HTTP Client**: Axios
- **Icons**: Lucide React

## Project Structure

```
frontend/
├── app/
│   ├── (auth)/              # Authentication pages
│   │   ├── login/
│   │   └── register/
│   ├── storefront/          # Main application pages
│   │   ├── cart/
│   │   ├── categories/
│   │   ├── checkout/
│   │   ├── orders/
│   │   └── products/
│   ├── layout.tsx           # Root layout
│   └── page.tsx             # Home page (redirects)
├── components/
│   ├── auth/                # Authentication components
│   ├── cart/                # Shopping cart components
│   ├── checkout/            # Checkout components
│   ├── products/            # Product display components
│   └── ui/                  # shadcn/ui components
├── lib/
│   ├── api/                 # API client functions
│   ├── auth/                # Authentication context
│   └── cart/                # Cart context
├── types/                   # TypeScript type definitions
└── tests/                   # Unit and E2E tests
```

## Setup Instructions

### Prerequisites

- Node.js 18+ or 20+
- npm, yarn, or pnpm

### Installation

1. Clone the repository
2. Navigate to the frontend directory:

   ```bash
   cd frontend
   ```

3. Install dependencies:

   ```bash
   npm install
   # or
   yarn install
   # or
   pnpm install
   ```

4. Create `.env.local` file from example:

   ```bash
   cp .env.local.example .env.local
   ```

5. Configure environment variables in `.env.local`:

   ```env
   NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
   ```

6. Start the development server:

   ```bash
   npm run dev
   # or
   yarn dev
   # or
   pnpm dev
   ```

   The app will be available at `http://localhost:3000`

### Build for Production

```bash
npm run build
npm run start
```

## Available Scripts

- `npm run dev` - Start development server
- `npm run build` - Build production bundle
- `npm run start` - Start production server
- `npm run lint` - Run ESLint
- `npm run format` - Format code with Prettier

## Features

### Authentication

- User registration with email and password
- User login with JWT token storage
- Protected routes (automatic redirect to login)
- Logout functionality

### Product Browsing

- Homepage with category list
- Category detail pages with product grid
- Product detail pages with description and pricing
- Add to cart from product pages

### Shopping Cart

- Persistent cart (stored on backend)
- Add/remove items
- Update quantities
- Cart summary with totals
- Cart badge in header showing item count

### Checkout

- Customer information form with validation
- Order summary review
- Order creation with simulated payment
- Order confirmation page
- Order history

## Environment Variables

| Variable              | Description          | Default | Required |
| --------------------- | -------------------- | ------- | -------- |
| `NEXT_PUBLIC_API_URL` | Backend API base URL | -       | Yes      |

## Project Conventions

### File Naming

- Components: PascalCase (e.g., `ProductCard.tsx`)
- Pages: kebab-case (e.g., `product-detail.tsx`)
- Utilities: camelCase (e.g., `tokenStorage.ts`)

### Component Structure

- Use `'use client'` directive for client components
- Prefer function components with hooks
- Extract reusable logic into custom hooks
- Use TypeScript interfaces for props

### Styling

- Use Tailwind utility classes
- Follow shadcn/ui component patterns
- Maintain consistent spacing and colors
- Responsive design (mobile-first)

## Key Components

### Context Providers

- **AuthContext** (`lib/auth/auth-context.tsx`)
  - Manages user authentication state
  - Provides login, logout, register functions
  - Handles JWT token storage

- **CartContext** (`lib/cart/cart-context.tsx`)
  - Manages shopping cart state
  - Provides cart operations (add, update, remove, clear)
  - Syncs with backend API

### Protected Routes

Use the `ProtectedRoute` component to protect authenticated pages:

```tsx
import { ProtectedRoute } from '@/components/auth/protected-route';

export default function MyPage() {
  return (
    <ProtectedRoute>
      <YourContent />
    </ProtectedRoute>
  );
}
```

### API Client

The API client (`lib/api/client.ts`) includes:

- Automatic JWT token injection
- Base URL configuration
- Request/response interceptors
- Centralized error handling

Example usage:

```tsx
import { getProducts } from '@/lib/api/products';

const products = await getProducts({ category_id: 1 });
```

## Testing

Run unit tests:

```bash
npm run test
```

Run E2E tests:

```bash
npm run test:e2e
```

Run with coverage:

```bash
npm run test:coverage
```

## Code Quality

Format code:

```bash
npm run format
```

Lint code:

```bash
npm run lint
```

Fix linting issues:

```bash
npm run lint:fix
```

## Accessibility

The application follows WCAG 2.1 AA guidelines:

- Semantic HTML elements
- ARIA labels for interactive elements
- Keyboard navigation support
- Sufficient color contrast
- Screen reader compatibility

## Performance

- Server-side rendering for initial page loads
- Automatic code splitting
- Optimized images with next/image (when implemented)
- Lazy loading for large components
- Optimistic UI updates for cart operations

## Browser Support

- Chrome (last 2 versions)
- Firefox (last 2 versions)
- Safari (last 2 versions)
- Edge (last 2 versions)

## Development Tips

1. Use the React DevTools browser extension for debugging
2. Check the Network tab for API request/response issues
3. JWT tokens are stored in localStorage (check Application tab)
4. Use the shadcn/ui CLI to add new components:
   ```bash
   npx shadcn@latest add button
   ```

## Common Issues

### API Connection Errors

- Verify backend is running on correct port
- Check `NEXT_PUBLIC_API_URL` in `.env.local`
- Ensure CORS is configured correctly on backend

### Authentication Issues

- Clear localStorage if token is corrupted
- Verify JWT secret matches between frontend/backend
- Check token expiration (24 hours)

### Build Errors

- Delete `.next` folder and rebuild
- Clear npm cache: `npm cache clean --force`
- Delete `node_modules` and reinstall

## Deployment

### Vercel (Recommended)

1. Push code to GitHub
2. Connect repository to Vercel
3. Set environment variables
4. Deploy

### Docker

```bash
docker build -t mini-storefront-frontend .
docker run -p 3000:3000 -e NEXT_PUBLIC_API_URL=<your-api-url> mini-storefront-frontend
```

### Self-Hosted

```bash
npm run build
npm run start
# Or use PM2 for production
pm2 start npm --name "mini-storefront" -- start
```

## License

MIT
