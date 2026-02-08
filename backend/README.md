# Mini Storefront Backend

Go-based REST API backend for the Mini Storefront e-commerce application.

## Tech Stack

- **Language**: Go 1.21+
- **Web Framework**: Fiber v2
- **ORM**: GORM
- **Database**: SQLite
- **Authentication**: JWT (golang-jwt/jwt/v5)
- **Password Hashing**: bcrypt

## Project Structure

```
backend/
├── cmd/server/           # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── handlers/        # HTTP request handlers
│   ├── middleware/      # HTTP middleware (auth, CORS, logging)
│   ├── models/          # Database models
│   ├── repositories/    # Data access layer
│   └── services/        # Business logic
├── migrations/          # SQL migration files
├── db/                  # SQLite database file
└── tests/              # Unit and integration tests
```

## Setup Instructions

### Prerequisites

- Go 1.21 or higher
- SQLite3

### Installation

1. Clone the repository
2. Navigate to the backend directory:
   ```bash
   cd backend
   ```

3. Install dependencies:
   ```bash
   go mod download
   ```

4. Create `.env` file from example:
   ```bash
   cp .env.example .env
   ```

5. Configure environment variables in `.env`:
   ```env
   PORT=8080
   DB_PATH=./db/storefront.db
   JWT_SECRET=your-secret-key-here-change-in-production
   CORS_ORIGIN=http://localhost:3000
   ```

6. Run database migrations:
   ```bash
   # Migrations are auto-applied on server start
   # Database will be created with schema and seed data
   ```

7. Start the server:
   ```bash
   go run cmd/server/main.go
   ```

   The API will be available at `http://localhost:8080`

### Build for Production

```bash
go build -o server cmd/server/main.go
./server
```

## API Endpoints

### Authentication

- `POST /api/v1/auth/register` - Register new user
  - Body: `{"email": "user@example.com", "password": "password123", "name": "John Doe"}`
  - Returns: `{"token": "jwt-token", "user": {...}}`

- `POST /api/v1/auth/login` - Login user
  - Body: `{"email": "user@example.com", "password": "password123"}`
  - Returns: `{"token": "jwt-token", "user": {...}}`

- `POST /api/v1/auth/logout` - Logout user (client-side token removal)
  - Requires: JWT token in Authorization header

- `GET /api/v1/auth/me` - Get current user
  - Requires: JWT token in Authorization header
  - Returns: `{"id": 1, "email": "user@example.com", "name": "John Doe"}`

### Categories

- `GET /api/v1/categories` - List all categories
  - Returns: `[{"id": 1, "name": "Electronics", ...}]`

- `GET /api/v1/categories/:id` - Get category by ID
  - Returns: `{"id": 1, "name": "Electronics", ...}`

### Products

- `GET /api/v1/products` - List all products
  - Query params: `category_id`, `page`, `page_size`
  - Returns: `[{"id": 1, "name": "Product", "price": 99.99, ...}]`

- `GET /api/v1/products/:id` - Get product by ID
  - Returns: `{"id": 1, "name": "Product", "price": 99.99, ...}`

### Cart (Protected)

All cart endpoints require JWT authentication.

- `GET /api/v1/cart` - Get user's cart
  - Returns: `{"id": 1, "items": [...], "updated_at": "..."}`

- `POST /api/v1/cart/items` - Add item to cart
  - Body: `{"product_id": 1, "quantity": 2}`
  - Returns: Updated cart

- `PUT /api/v1/cart/items/:id` - Update cart item quantity
  - Body: `{"quantity": 3}`
  - Returns: Updated cart

- `DELETE /api/v1/cart/items/:id` - Remove item from cart
  - Returns: Updated cart

- `DELETE /api/v1/cart` - Clear cart
  - Returns: Empty cart

### Orders (Protected)

All order endpoints require JWT authentication.

- `POST /api/v1/orders` - Create order from cart
  - Body: `{"customer_name": "John Doe", "customer_email": "john@example.com", "shipping_address": "123 Main St"}`
  - Returns: Created order with order number

- `GET /api/v1/orders` - Get user's orders
  - Returns: `[{"id": 1, "order_number": "ORD-20260208-1234", ...}]`

- `GET /api/v1/orders/:id` - Get order by ID
  - Returns: Order details with items

- `GET /api/v1/orders/by-number/:orderNumber` - Get order by order number
  - Returns: Order details with items

## Environment Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `PORT` | Server port | `8080` | No |
| `DB_PATH` | SQLite database file path | `./db/storefront.db` | No |
| `JWT_SECRET` | Secret key for JWT signing | - | Yes |
| `CORS_ORIGIN` | Allowed CORS origin | `http://localhost:3000` | No |

## Database Schema

The database includes the following tables:

- `users` - User accounts
- `categories` - Product categories (seeded with 3 categories)
- `products` - Products (seeded with 30 products)
- `carts` - User shopping carts
- `cart_items` - Cart line items
- `orders` - Completed orders
- `order_items` - Order line items

## Testing

Run unit tests:
```bash
go test ./internal/...
```

Run integration tests:
```bash
go test ./tests/integration/...
```

Run with coverage:
```bash
go test -cover ./...
```

## Code Quality

Format code:
```bash
go fmt ./...
```

Run linter:
```bash
golangci-lint run
```

## Security Notes

- Passwords are hashed using bcrypt with cost factor 12
- JWT tokens expire after 24 hours
- CORS is configured to allow only the frontend origin
- Protected routes require valid JWT token
- Input validation is performed on all endpoints

## Development Tips

1. The database is automatically created and seeded on first run
2. JWT secret must be changed in production
3. Use a proper database (PostgreSQL/MySQL) for production
4. Enable rate limiting for production deployment
5. Use environment-specific configuration files

## License

MIT
