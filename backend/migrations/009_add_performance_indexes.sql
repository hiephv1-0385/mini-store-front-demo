-- Migration: Add performance indexes
-- Description: Add compound indexes for frequently queried tables

-- Cart items: Optimize lookups by cart and product
CREATE INDEX IF NOT EXISTS idx_cart_items_cart_product ON cart_items(cart_id, product_id);

-- Order items: Optimize lookups by order
CREATE INDEX IF NOT EXISTS idx_order_items_order_product ON order_items(order_id, product_id);

-- Orders: Optimize user order lookups
CREATE INDEX IF NOT EXISTS idx_orders_user_created ON orders(user_id, created_at DESC);

-- Orders: Optimize order number lookups
CREATE INDEX IF NOT EXISTS idx_orders_order_number ON orders(order_number);

-- Products: Optimize category filtering
CREATE INDEX IF NOT EXISTS idx_products_category_name ON products(category_id, name);

-- Carts: Optimize user cart lookups  
CREATE INDEX IF NOT EXISTS idx_carts_user_updated ON carts(user_id, updated_at DESC);
