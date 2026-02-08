# 🛒 Mini Storefront

A modern, full-stack e-commerce application built with Next.js and Go, featuring user authentication, product browsing, shopping cart, and checkout functionality.

![Mini Storefront](https://images.unsplash.com/photo-1557821840-3a63f95609a7?w=800)

## ✨ Features

### 🔐 User Authentication
- User registration and login
- JWT-based authentication
- Protected routes and API endpoints
- Secure password hashing with bcrypt

### 🛍️ Product Browsing
- Browse products by categories
- View product details with images
- Search and filter products
- Responsive product grid layout

### 🛒 Shopping Cart
- Add/remove items from cart
- Update item quantities
- Real-time cart total calculation
- Persistent cart across sessions

### 💳 Checkout & Orders
- Complete checkout process
- Order history tracking
- Order detail view with items
- Order status management

### 🎨 Modern UI/UX
- Responsive design for all devices
- Clean and intuitive interface
- Beautiful product and category images
- Smooth animations and transitions
- Shopping bag icon with gradient logo

## 🚀 Tech Stack

### Frontend
- **Framework**: [Next.js 14](https://nextjs.org/) (React 18, App Router)
- **Language**: TypeScript
- **Styling**: Tailwind CSS
- **UI Components**: [shadcn/ui](https://ui.shadcn.com/)
- **Icons**: [Lucide React](https://lucide.dev/)
- **HTTP Client**: Axios
- **Image Optimization**: Next.js Image component with Unsplash integration

### Backend
- **Language**: Go 1.21
- **Web Framework**: [Fiber v2](https://gofiber.io/)
- **ORM**: [GORM](https://gorm.io/)
- **Database**: SQLite (development)
- **Authentication**: JWT (golang-jwt/jwt)
- **Password Hashing**: bcrypt
- **Environment**: Fiber middleware (CORS, Logger, Error Handler)

### DevOps
- **Containerization**: Docker & Docker Compose
- **Multi-stage Builds**: Optimized production images
- **Health Checks**: Container health monitoring
- **Networking**: Isolated Docker network

## 📋 Prerequisites

Before running this project, make sure you have installed:

- [Docker](https://www.docker.com/get-started) (v20.10+)
- [Docker Compose](https://docs.docker.com/compose/install/) (v2.0+)

*For local development without Docker:*
- [Go](https://golang.org/dl/) (v1.21+)
- [Node.js](https://nodejs.org/) (v18+)
- [npm](https://www.npmjs.com/) or [yarn](https://yarnpkg.com/)

## 🛠️ Installation

### Using Docker (Recommended)

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd mini-storefront-demo
   ```

2. **Build and start containers**
   ```bash
   docker compose up -d
   ```

3. **Wait for services to be healthy**
   ```bash
   docker compose ps
   ```

4. **Access the application**
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080
   - API Health Check: http://localhost:8080/health

### Local Development Setup

#### Backend Setup

1. **Navigate to backend directory**
   ```bash
   cd backend
   ```

2. **Install Go dependencies**
   ```bash
   go mod download
   ```

3. **Create environment file**
   ```bash
   cp .env.example .env
   ```

4. **Edit `.env` with your configuration**
   ```env
   PORT=8080
   DB_PATH=./db/storefront.db
   JWT_SECRET=your-super-secret-jwt-key-change-this-in-production
   CORS_ORIGIN=http://localhost:3000
   ```

5. **Run the backend server**
   ```bash
   go run cmd/server/main.go
   ```

#### Frontend Setup

1. **Navigate to frontend directory**
   ```bash
   cd frontend
   ```

2. **Install dependencies**
   ```bash
   npm install
   # or
   yarn install
   ```

3. **Create environment file**
   ```bash
   cp .env.local.example .env.local
   ```

4. **Edit `.env.local` with your configuration**
   ```env
   NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
   ```

5. **Run the development server**
   ```bash
   npm run dev
   # or
   yarn dev
   ```

6. **Access the application**
   Open [http://localhost:3000](http://localhost:3000) in your browser

## 🌱 Database & Seed Data

### Automatic Seeding (Docker)

When using Docker Compose, the database is automatically initialized and seeded on first run.

### Manual Seeding (Local Development)

The application automatically seeds data when the database is empty on startup. The seed data includes:

#### Categories (5 total)
1. **Electronics** - Electronic devices and accessories
2. **Clothing** - Apparel and fashion items
3. **Books** - Books and reading materials
4. **Home & Kitchen** - Home appliances and kitchen essentials
5. **Sports & Outdoors** - Sports equipment and outdoor gear

#### Products (20 total, 4 per category)
- Each product includes: name, description, price, and image
- Images sourced from Unsplash
- Products distributed evenly across categories

### Reset Database

To reset and re-seed the database:

**Using Docker:**
```bash
docker compose down
rm -f backend/db/*.db
docker compose up -d
```

**Local Development:**
```bash
rm -f backend/db/storefront.db
# Restart the backend server
```

## 📁 Project Structure

```
mini-storefront-demo/
├── backend/                    # Go backend service
│   ├── cmd/
│   │   └── server/
│   │       └── main.go        # Application entry point
│   ├── internal/
│   │   ├── config/            # Database configuration & seeding
│   │   ├── handlers/          # HTTP request handlers
│   │   ├── middleware/        # Authentication, CORS, logging
│   │   ├── models/            # Database models (GORM)
│   │   ├── repositories/      # Data access layer
│   │   ├── services/          # Business logic
│   │   └── utils/             # Helper functions
│   ├── migrations/            # SQL migration files
│   ├── db/                    # SQLite database files (gitignored)
│   ├── tests/                 # Unit and integration tests
│   ├── Dockerfile             # Backend container image
│   ├── go.mod                 # Go dependencies
│   └── README.md              # Backend documentation
│
├── frontend/                  # Next.js frontend application
│   ├── app/                   # Next.js App Router
│   │   ├── (auth)/           # Authentication pages
│   │   │   ├── login/
│   │   │   └── register/
│   │   └── storefront/       # Main application pages
│   │       ├── cart/
│   │       ├── categories/
│   │       ├── checkout/
│   │       ├── orders/
│   │       └── products/
│   ├── components/            # React components
│   │   ├── auth/             # Auth-related components
│   │   ├── cart/             # Shopping cart components
│   │   ├── checkout/         # Checkout flow components
│   │   ├── products/         # Product display components
│   │   └── ui/               # shadcn/ui components
│   ├── lib/                   # Utility libraries
│   │   ├── api/              # API client functions
│   │   ├── auth/             # Auth context & utilities
│   │   └── cart/             # Cart context & utilities
│   ├── types/                 # TypeScript type definitions
│   ├── Dockerfile             # Frontend container image
│   ├── package.json           # Node.js dependencies
│   ├── next.config.mjs        # Next.js configuration
│   ├── tailwind.config.ts     # Tailwind CSS configuration
│   └── README.md              # Frontend documentation
│
├── specs/                     # Project specifications
│   └── 001-online-store/
│       ├── spec.md            # Feature specifications
│       ├── tasks.md           # Implementation tasks
│       ├── plan.md            # Technical plan
│       ├── data-model.md      # Database schema
│       └── contracts/         # API contracts
│
├── docker-compose.yml         # Docker Compose configuration
├── docker-compose.dev.yml     # Development overrides
├── DOCKER.md                  # Docker documentation
└── README.md                  # This file
```

## 🔧 Configuration

### Backend Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `DB_PATH` | SQLite database path | `./db/storefront.db` |
| `JWT_SECRET` | JWT signing secret | *Required* |
| `CORS_ORIGIN` | Allowed CORS origin | `http://localhost:3000` |

### Frontend Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `NEXT_PUBLIC_API_URL` | Backend API URL | `http://localhost:8080/api/v1` |

## 🧪 Testing

### Backend Tests
```bash
cd backend
go test ./...
```

### Frontend Tests
```bash
cd frontend
npm test
# or
yarn test
```

## 📝 API Documentation

### Authentication Endpoints
- `POST /api/v1/auth/register` - Register a new user
- `POST /api/v1/auth/login` - Login and get JWT token

### Product Endpoints (Protected)
- `GET /api/v1/categories` - Get all categories
- `GET /api/v1/categories/:id` - Get category by ID
- `GET /api/v1/products` - Get products (with pagination & filters)
- `GET /api/v1/products/:id` - Get product by ID

### Cart Endpoints (Protected)
- `GET /api/v1/cart` - Get user's cart
- `POST /api/v1/cart/items` - Add item to cart
- `PUT /api/v1/cart/items/:id` - Update cart item quantity
- `DELETE /api/v1/cart/items/:id` - Remove item from cart
- `DELETE /api/v1/cart` - Clear cart

### Order Endpoints (Protected)
- `GET /api/v1/orders` - Get user's orders
- `GET /api/v1/orders/:id` - Get order details
- `POST /api/v1/orders` - Create order from cart

## 🐛 Troubleshooting

### Database Issues

**Problem**: Database locked or permission errors
```bash
# Solution: Reset database
docker compose down
rm -f backend/db/*.db
docker compose up -d
```

### Port Already in Use

**Problem**: Port 3000 or 8080 is already in use
```bash
# Solution: Change ports in docker-compose.yml or stop conflicting services
lsof -ti:3000 | xargs kill -9
lsof -ti:8080 | xargs kill -9
```

### Docker Build Fails

**Problem**: Build errors or out-of-memory
```bash
# Solution: Clean Docker cache and rebuild
docker system prune -a
docker compose build --no-cache
```

### Image Loading Issues

**Problem**: Product/category images not displaying
- Check Next.js configuration in `next.config.mjs`
- Verify Unsplash is accessible from your network
- Check browser console for CORS errors

## 🚀 Deployment

### Production Considerations

1. **Environment Variables**
   - Change `JWT_SECRET` to a strong, random value
   - Update `CORS_ORIGIN` to your production domain
   - Set `NODE_ENV=production` for frontend

2. **Database**
   - Consider migrating to PostgreSQL or MySQL for production
   - Set up regular database backups
   - Configure connection pooling

3. **Security**
   - Enable HTTPS/TLS
   - Implement rate limiting
   - Set up monitoring and logging
   - Review and update CORS policies

4. **Performance**
   - Enable CDN for static assets
   - Configure image optimization
   - Set up database indexing
   - Implement caching strategies

## 👥 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- [Next.js](https://nextjs.org/) - React framework
- [Go Fiber](https://gofiber.io/) - Web framework
- [GORM](https://gorm.io/) - ORM library
- [shadcn/ui](https://ui.shadcn.com/) - UI components
- [Unsplash](https://unsplash.com/) - Product images
- [Lucide](https://lucide.dev/) - Icon library

## 📞 Support

For issues, questions, or contributions, please open an issue on the repository.

---

**Built with ❤️ using Next.js and Go**
