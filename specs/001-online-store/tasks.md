# Tasks: Mini Storefront - Online Store

**Input**: Design documents from `/specs/001-online-store/`  
**Prerequisites**: plan.md, spec.md (4 user stories), data-model.md (7 entities), contracts/ (2 APIs)  
**Branch**: `001-online-store`  
**Generated**: 2026-02-08

**Organization**: Tasks grouped by user story for independent implementation and incremental delivery.

## Format: `- [ ] [ID] [P?] [Story?] Description with file path`

- **[P]**: Parallelizable (different files, no blocking dependencies)
- **[Story]**: User story label (US0=Auth, US1=Browse, US2=Cart, US3=Checkout)
- File paths use `/` separator, assume backend/ and frontend/ structure

---

## Phase 1: Setup (Project Initialization)

**Purpose**: Create project structure, install dependencies, configure tooling

- [X] T001 Create backend directory structure: cmd/server/, internal/{config,models,handlers,services,repositories,middleware}, migrations/, db/, tests/{unit,integration}
- [X] T002 Create frontend directory structure: app/{(auth),(storefront)}/,components/,lib/{api,auth,cart},types/,tests/{unit,e2e}
- [X] T003 [P] Initialize Go module in backend/ with go.mod (fiber v2, gorm, sqlite driver, bcrypt, jwt-go, testify)
- [X] T004 [P] Initialize Next.js project in frontend/ with package.json (react 18, next 14, typescript, tailwind, shadcn/ui)
- [X] T005 [P] Setup golangci-lint configuration in backend/.golangci.yml
- [X] T006 [P] Setup ESLint + Prettier configuration in frontend/.eslintrc.json and .prettierrc
- [X] T007 [P] Create backend/.env.example (PORT, DB_PATH, JWT_SECRET, CORS_ORIGIN)
- [X] T008 [P] Create frontend/.env.local.example (NEXT_PUBLIC_API_URL)
- [X] T009 [P] Setup Tailwind config in frontend/tailwind.config.ts with shadcn/ui theme
- [X] T010 [P] Initialize shadcn/ui in frontend/ with basic components (button, card, form, input, label)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure required by ALL user stories

**⚠️ CRITICAL**: No user story work can begin until foundational tasks complete

### Database & Models

- [X] T011 Create database schema SQL in backend/migrations/001_create_users.sql (users table with indexes)
- [X] T012 [P] Create backend/migrations/002_create_categories.sql (categories table)
- [X] T013 [P] Create backend/migrations/003_create_products.sql (products table with foreign keys)
- [X] T014 Create backend/migrations/004_create_carts.sql (carts table linked to users)
- [X] T015 Create backend/migrations/005_create_cart_items.sql (cart_items with composite unique index)
- [X] T016 Create backend/migrations/006_create_orders.sql (orders table with user_id FK)
- [X] T017 Create backend/migrations/007_create_order_items.sql (order_items table)
- [X] T018 Create backend/migrations/008_seed_data.sql (categories: Electronics, Clothing, Books; products: 20-30 items)
- [X] T019 Create GORM models in backend/internal/models/user.go (User struct with json:"-" for password)
- [X] T020 [P] Create backend/internal/models/category.go (Category struct)
- [X] T021 [P] Create backend/internal/models/product.go (Product struct with Category relationship)
- [X] T022 [P] Create backend/internal/models/cart.go (Cart and CartItem structs)
- [X] T023 [P] Create backend/internal/models/order.go (Order and OrderItem structs)

### Configuration & Database Connection

- [X] T024 Create backend/internal/config/config.go (load env vars, validate config)
- [X] T025 Create backend/internal/config/database.go (GORM connection, auto-migrate, seed data loader)
- [X] T026 Create backend/cmd/server/main.go entry point (load config, connect DB, setup router, start server)

### Middleware & Error Handling

- [X] T027 [P] Create backend/internal/middleware/cors.go (CORS headers for frontend origin)
- [X] T028 [P] Create backend/internal/middleware/logger.go (request/response logging)
- [X] T029 Create backend/internal/middleware/auth.go (JWT validation, extract user ID from token)
- [X] T030 [P] Create backend/internal/middleware/error_handler.go (centralized error responses)

### TypeScript Types (Frontend)

- [X] T031 [P] Create frontend/types/models.ts (User, Category, Product, Cart, CartItem, Order, OrderItem interfaces)
- [X] T032 [P] Create frontend/types/auth.ts (LoginRequest, RegisterRequest, AuthResponse interfaces)
- [X] T033 [P] Create frontend/types/api.ts (ApiResponse, ApiError, PaginatedResponse types)

### API Client Setup (Frontend)

- [X] T034 Create frontend/lib/api/client.ts (Axios instance with base URL, auth token interceptor)
- [X] T035 Create frontend/lib/api/error-handler.ts (centralized API error handling)

**Checkpoint**: Foundation complete - parallel user story implementation can now begin

---

## Phase 3: User Story 0 - User Authentication (Priority: P0) 🔑 REQUIRED

**Goal**: Enable user registration and login for personalized shopping experience

**Independent Test**: Register new account → logout → login → verify protected routes redirect

### Backend Authentication

- [X] T036 [P] [US0] Create backend/internal/repositories/user_repository.go (CreateUser, FindByEmail, UpdateLastLogin)
- [X] T037 [US0] Create backend/internal/services/auth_service.go (Register, Login, ValidateToken, HashPassword, ComparePassword with bcrypt)
- [X] T038 [US0] Create backend/internal/handlers/auth_handler.go (POST /auth/register, POST /auth/login, POST /auth/logout, GET /auth/me)
- [X] T039 [US0] Add auth routes to backend/cmd/server/main.go (mount auth handlers)
- [ ] T040 [US0] Write backend/tests/unit/auth_service_test.go (test password hashing, registration, login logic)
- [ ] T041 [US0] Write backend/tests/integration/auth_api_test.go (test register/login/logout endpoints)

### Frontend Authentication

- [X] T042 [P] [US0] Create frontend/lib/auth/auth-context.tsx (React context for user state, login/logout functions)
- [X] T043 [P] [US0] Create frontend/lib/auth/token-storage.ts (save/get/remove JWT from localStorage or cookie)
- [X] T044 [P] [US0] Create frontend/lib/api/auth.ts (registerUser, loginUser, logoutUser, getCurrentUser API calls)
- [X] T045 [P] [US0] Create frontend/components/auth/protected-route.tsx (HOC to protect routes, redirect to login)
- [X] T046 [US0] Create frontend/app/(auth)/register/page.tsx (registration form with email/password validation)
- [X] T047 [US0] Create frontend/app/(auth)/login/page.tsx (login form with error handling)
- [X] T048 [P] [US0] Create frontend/components/auth/auth-provider.tsx (wrap app with AuthContext, check token on mount)
- [X] T049 [US0] Update frontend/app/layout.tsx (wrap children with AuthProvider)
- [X] T050 [US0] Create frontend/components/auth/logout-button.tsx (logout button component)

### Testing

- [ ] T051 [US0] Write frontend/tests/unit/auth-context.test.tsx (test login/logout state management)
- [ ] T052 [US0] Write frontend/tests/e2e/auth.spec.ts (Playwright: register → login → logout → protected route redirect)

**Checkpoint**: Authentication complete - users can register, login, and access protected routes

---

## Phase 4: User Story 1 - Browse and View Products (Priority: P1) 🛍️ MVP CORE

**Goal**: Display products by category, show product details

**Independent Test**: Homepage loads categories → click category → see products → click product → see details

### Backend Product APIs

- [ ] T053 [P] [US1] Create backend/internal/repositories/category_repository.go (FindAll, FindByID)
- [ ] T054 [P] [US1] Create backend/internal/repositories/product_repository.go (FindAll, FindByID, FindByCategoryID with pagination)
- [ ] T055 [US1] Create backend/internal/handlers/category_handler.go (GET /categories, GET /categories/:id)
- [ ] T056 [US1] Create backend/internal/handlers/product_handler.go (GET /products, GET /products/:id with query filters)
- [ ] T057 [US1] Add product routes to backend/cmd/server/main.go (mount category/product handlers, apply auth middleware)
- [ ] T058 [US1] Write backend/tests/unit/product_repository_test.go (test category filtering, pagination)
- [ ] T059 [US1] Write backend/tests/integration/products_api_test.go (test GET /products, GET /categories endpoints)

### Frontend Product Browsing

- [ ] T060 [P] [US1] Create frontend/lib/api/products.ts (getCategories, getCategoryById, getProducts, getProductById)
- [ ] T061 [P] [US1] Create frontend/components/products/product-card.tsx (shadcn Card with image, name, price, Add to Cart button)
- [ ] T062 [P] [US1] Create frontend/components/products/category-list.tsx (grid of category cards)
- [ ] T063 [US1] Create frontend/app/(storefront)/page.tsx (homepage with category list and featured products)
- [ ] T064 [US1] Create frontend/app/(storefront)/categories/[id]/page.tsx (category detail page with product grid)
- [ ] T065 [US1] Create frontend/app/(storefront)/products/[id]/page.tsx (product detail page with description, price, Add to Cart)
- [ ] T066 [P] [US1] Create frontend/components/products/product-grid.tsx (responsive grid layout for products)
- [ ] T067 [US1] Wrap storefront routes with ProtectedRoute in frontend/app/(storefront)/layout.tsx

### Testing

- [ ] T068 [US1] Write frontend/tests/unit/product-card.test.tsx (Jest: test rendering, add to cart button)
- [ ] T069 [US1] Write frontend/tests/e2e/browse-products.spec.ts (Playwright: login → browse categories → view product details)

**Checkpoint**: Product browsing complete - users can explore catalog by category

---

## Phase 5: User Story 2 - Shopping Cart Management (Priority: P2) 🛒

**Goal**: Add products to cart, modify quantities, view cart summary

**Independent Test**: Add product to cart → view cart → change quantity → remove item → verify persistence

### Backend Cart APIs

- [ ] T070 [P] [US2] Create backend/internal/repositories/cart_repository.go (FindByUserID, CreateCart, AddItem, UpdateItem, RemoveItem, ClearCart)
- [ ] T071 [US2] Create backend/internal/services/cart_service.go (GetOrCreateCart, AddToCart, UpdateQuantity, RemoveFromCart, CalculateTotals)
- [ ] T072 [US2] Create backend/internal/handlers/cart_handler.go (GET /cart, POST /cart/items, PUT /cart/items/:id, DELETE /cart/items/:id, DELETE /cart)
- [ ] T073 [US2] Add cart routes to backend/cmd/server/main.go (mount cart handlers with auth middleware)
- [ ] T074 [US2] Write backend/tests/unit/cart_service_test.go (test cart calculations, quantity updates, duplicate product handling)
- [ ] T075 [US2] Write backend/tests/integration/cart_api_test.go (test cart CRUD operations, verify user isolation)

### Frontend Cart Management

- [ ] T076 [P] [US2] Create frontend/lib/api/cart.ts (getCart, addToCart, updateCartItem, removeCartItem, clearCart)
- [ ] T077 [P] [US2] Create frontend/lib/cart/cart-context.tsx (React context for cart state, optimistic updates)
- [ ] T078 [P] [US2] Create frontend/components/cart/cart-item.tsx (cart item row with quantity controls, remove button)
- [ ] T079 [P] [US2] Create frontend/components/cart/cart-summary.tsx (subtotal, item count, checkout button)
- [ ] T080 [US2] Create frontend/app/(storefront)/cart/page.tsx (cart page with item list and summary)
- [ ] T081 [US2] Update frontend/components/products/product-card.tsx (implement Add to Cart button with cart context)
- [ ] T082 [US2] Update frontend/app/(storefront)/products/[id]/page.tsx (add to cart functionality on product detail)
- [ ] T083 [P] [US2] Create frontend/components/cart/cart-badge.tsx (header icon with item count)
- [ ] T084 [US2] Update frontend/app/(storefront)/layout.tsx (add cart badge to header)

### Testing

- [ ] T085 [US2] Write frontend/tests/unit/cart-context.test.tsx (test add/update/remove cart operations)
- [ ] T086 [US2] Write frontend/tests/unit/cart-item.test.tsx (test quantity controls, remove button)
- [ ] T087 [US2] Write frontend/tests/e2e/cart-management.spec.ts (Playwright: add products → modify cart → verify persistence after page refresh)

**Checkpoint**: Cart management complete - users can manage their shopping cart

---

## Phase 6: User Story 3 - Checkout Process (Priority: P3) 💳

**Goal**: Complete order with customer information and simulated payment

**Independent Test**: Cart with items → checkout → fill form → place order → see confirmation → verify cart cleared

### Backend Order APIs

- [ ] T088 [P] [US3] Create backend/internal/repositories/order_repository.go (CreateOrder, FindByID, FindByOrderNumber, FindByUserID)
- [ ] T089 [US3] Create backend/internal/services/order_service.go (CreateOrder, GenerateOrderNumber, ValidateCartItems, SimulatePayment)
- [ ] T090 [US3] Create backend/internal/handlers/order_handler.go (POST /orders, GET /orders/:id, GET /orders/by-number/:orderNumber)
- [ ] T091 [US3] Add order routes to backend/cmd/server/main.go (mount order handlers with auth middleware)
- [ ] T092 [US3] Write backend/tests/unit/order_service_test.go (test order creation, total calculation, order number generation)
- [ ] T093 [US3] Write backend/tests/integration/orders_api_test.go (test order creation, empty cart validation)

### Frontend Checkout Flow

- [ ] T094 [P] [US3] Create frontend/lib/api/orders.ts (createOrder, getOrderById, getOrderByNumber)
- [ ] T095 [P] [US3] Create frontend/components/checkout/checkout-form.tsx (customer info form with validation)
- [ ] T096 [P] [US3] Create frontend/components/checkout/order-summary.tsx (read-only cart summary for checkout)
- [ ] T097 [US3] Create frontend/app/(storefront)/checkout/page.tsx (checkout page with form and summary, empty cart check)
- [ ] T098 [US3] Create frontend/app/(storefront)/orders/[id]/page.tsx (order confirmation page with order details)
- [ ] T099 [US3] Update frontend/components/cart/cart-summary.tsx (add "Proceed to Checkout" button)
- [ ] T100 [US3] Implement checkout submission in frontend/app/(storefront)/checkout/page.tsx (create order → clear cart → redirect to confirmation)

### Testing

- [ ] T101 [US3] Write frontend/tests/unit/checkout-form.test.tsx (test form validation, error messages)
- [ ] T102 [US3] Write frontend/tests/e2e/complete-checkout.spec.ts (Playwright: full purchase journey from login to confirmation)

**Checkpoint**: Checkout complete - users can place orders and receive confirmations

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Final touches, performance, accessibility, error handling

### Code Quality & Testing

- [X] T103 [P] Run golangci-lint on backend/, fix all warnings in backend/
- [X] T104 [P] Run ESLint + Prettier on frontend/, fix all warnings in frontend/
- [ ] T105 [P] Add Go doc comments to all public functions in backend/internal/{services,handlers}
- [ ] T106 [P] Add JSDoc comments to all API functions in frontend/lib/api/
- [ ] T107 [P] Verify 80% test coverage for backend (run go test -cover ./...)
- [ ] T108 [P] Verify 80% test coverage for frontend (run npm run test:coverage)
- [X] T109 Create backend/README.md (setup instructions, API endpoints, environment variables)
- [X] T110 Create frontend/README.md (setup instructions, available scripts, environment variables)

### Performance Requirements

- [X] T111 [P] Add database indexes for performance in backend/migrations/009_add_performance_indexes.sql (compound indexes on cart_items, order_items)
- [X] T112 [P] Implement pagination for GET /products in backend/internal/handlers/product_handler.go (limit 20 per page)
- [ ] T113 [P] Add Next.js Image optimization in frontend/components/products/product-card.tsx (use next/image component)
- [ ] T114 [P] Implement lazy loading for product images in frontend/components/products/product-grid.tsx
- [ ] T115 Run Lighthouse audit on frontend, ensure Time to Interactive <2s for homepage

### UX Consistency & Usability

- [ ] T116 [P] Add loading spinners to all async operations in frontend/components/ui/loading-spinner.tsx
- [ ] T117 [P] Add toast notifications for success/error messages in frontend/components/ui/toast.tsx (using shadcn toast)
- [ ] T118 [P] Implement optimistic UI updates for cart operations in frontend/lib/cart/cart-context.tsx
- [X] T119 [P] Add form validation with error messages in frontend/components/checkout/checkout-form.tsx (email format, required fields)
- [ ] T120 [P] Add empty states for cart, products, orders in frontend/components/ui/empty-state.tsx
- [ ] T121 Test responsive design on mobile (375x667), tablet (768x1024), desktop (1920x1080)
- [ ] T122 Verify keyboard navigation works for all interactive elements (tab through forms, cart, checkout)

### Accessibility (WCAG 2.1 AA)

- [ ] T123 [P] Add ARIA labels to all buttons in frontend/components/ (aria-label for icon buttons)
- [ ] T124 [P] Add semantic HTML to forms in frontend/app/(auth)/ and frontend/app/(storefront)/checkout/ (label for inputs)
- [ ] T125 [P] Add screen reader announcements for cart updates in frontend/lib/cart/cart-context.tsx (use aria-live regions)
- [ ] T126 [P] Verify 4.5:1 contrast ratio for all text in frontend/tailwind.config.ts (test with contrast checker)
- [ ] T127 Test with screen reader (NVDA or VoiceOver) on registration, login, checkout flows

### Error Handling

- [X] T128 [P] Add user-friendly error messages for all API errors in frontend/lib/api/error-handler.ts
- [ ] T129 [P] Implement retry logic for network failures in frontend/lib/api/client.ts (exponential backoff)
- [ ] T130 [P] Add error boundary for React errors in frontend/app/error.tsx (catch component errors)
- [X] T131 [P] Add validation for cart items during checkout in backend/internal/services/order_service.go (verify products exist, prices match)
- [ ] T132 Test error scenarios: network failure, invalid credentials, product not found, empty cart checkout

### Security

- [X] T133 [P] Verify password hashing uses bcrypt cost 12 in backend/internal/services/auth_service.go
- [X] T134 [P] Verify JWT secret is loaded from environment in backend/internal/config/config.go
- [ ] T135 [P] Add rate limiting for login endpoint in backend/internal/middleware/rate_limiter.go (max 5 attempts per minute)
- [X] T136 [P] Verify CORS allows only frontend origin in backend/internal/middleware/cors.go
- [X] T137 [P] Add input sanitization for user inputs in backend/internal/handlers/ (validate email, trim whitespace)
- [ ] T138 Test authentication: verify protected routes require valid JWT, expired tokens rejected

---

## Task Dependency Graph

**Legend**: → = depends on, || = can run in parallel

### Setup & Foundation (Sequential)
```
Phase 1 (T001-T010) → Phase 2 (T011-T035)
```

### User Stories (Parallel after Foundation)
```
Phase 2 Complete →
  ├─ Phase 3 [US0] (T036-T052) → Required for all others
  ├─ Phase 4 [US1] (T053-T069) → Depends on US0
  ├─ Phase 5 [US2] (T070-T087) → Depends on US0, US1
  └─ Phase 6 [US3] (T088-T102) → Depends on US0, US1, US2

Phase 6 Complete → Phase 7 Polish (T103-T138)
```

### Within Each Phase (Parallel Examples)
```
US0: T036, T042, T043, T044 can run || (different files)
US1: T053, T054, T060, T061, T062 can run || (different files)
US2: T076, T077, T078, T079 can run || (different files)
US3: T094, T095, T096 can run || (different files)
Polish: Most tasks T103-T138 can run || (independent concerns)
```

---

## Parallel Execution Opportunities

**Setup Phase** (limited parallelism):
- T003, T004 || (backend vs frontend init)
- T005, T006, T007, T008, T009, T010 || (config files)

**Foundation Phase** (high parallelism):
- Database migrations: T011, T012, T013 || (independent tables)
- Models: T019, T020, T021, T022, T023 || (independent files)
- Middleware: T027, T028, T030 || (independent concerns)
- TypeScript types: T031, T032, T033 || (independent files)

**User Story 0** (medium parallelism):
- Backend: T036 → T037 → T038 (sequential service/handler)
- Frontend: T042, T043, T044, T045 || then T046, T047 || then T048, T049, T050
- Tests can run after implementation

**User Story 1** (high parallelism):
- Backend: T053, T054 || then T055, T056 ||
- Frontend: T060, T061, T062 || then T063, T064, T065 ||

**User Story 2** (high parallelism):
- Backend: T070 → T071 → T072 (sequential)
- Frontend: T076, T077, T078, T079 || then cart pages

**User Story 3** (high parallelism):
- Backend: T088 → T089 → T090 (sequential)
- Frontend: T094, T095, T096 || then checkout pages

**Polish Phase** (very high parallelism):
- Almost all tasks T103-T138 can run || except T115, T121 (depend on implementation)

---

## Implementation Strategy

### MVP Delivery (Recommended Order)

**Week 1: Foundation + Authentication**
- Complete Phase 1 (Setup)
- Complete Phase 2 (Foundation)
- Complete Phase 3 (US0 - Authentication)
- **Deliverable**: Users can register and login

**Week 2: Product Browsing**
- Complete Phase 4 (US1 - Browse Products)
- **Deliverable**: Authenticated users can browse products by category

**Week 3: Cart & Checkout**
- Complete Phase 5 (US2 - Shopping Cart)
- Complete Phase 6 (US3 - Checkout)
- **Deliverable**: Complete purchase journey works end-to-end

**Week 4: Polish & Testing**
- Complete Phase 7 (Polish)
- E2E testing across all user stories
- Performance optimization
- **Deliverable**: Production-ready application

### Testing Strategy

**Test-First Approach** (Optional but Recommended):
1. Write contract tests for API endpoints (T040, T051, T058, T074, T092)
2. Watch tests fail
3. Implement functionality
4. Watch tests pass
5. Refactor with confidence

**Testing Milestones**:
- After US0: Auth flow works (T052)
- After US1: Product browsing works (T069)
- After US2: Cart management works (T087)
- After US3: Complete checkout works (T102)
- Before deployment: All E2E tests pass

---

## Summary

- **Total Tasks**: 138
- **User Stories**: 4 (US0 Authentication, US1 Browse, US2 Cart, US3 Checkout)
- **Phases**: 7 (Setup, Foundation, 4 User Stories, Polish)
- **MVP Scope**: US0 + US1 + US2 + US3 (all user stories required for complete flow)
- **Parallel Opportunities**: ~60% of tasks can run in parallel within phases
- **Estimated Timeline**: 4 weeks with 2 developers
- **Test Coverage Goal**: 80% minimum (backend + frontend)

**Critical Path**:
```
Setup → Foundation → Authentication → Browse → Cart → Checkout → Polish
```

**Independent Test Criteria**:
- US0: Register, login, logout, protected routes ✓
- US1: Browse categories and products ✓
- US2: Add/modify/remove cart items ✓
- US3: Complete checkout and see confirmation ✓

**Format Validation**: ✅ All 138 tasks follow checklist format with IDs, [P] markers, [Story] labels, and file paths
