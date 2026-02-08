-- Migration: Seed initial data
-- Version: 008
-- Description: Populates categories and products with pre-defined data

-- Insert Categories (5 categories)
INSERT INTO categories (name, description, display_order) VALUES
('Electronics', 'Electronic devices and accessories', 1),
('Clothing', 'Apparel and fashion items', 2),
('Books', 'Books and reading materials', 3),
('Home & Kitchen', 'Home appliances and kitchen essentials', 4),
('Sports & Outdoors', 'Sports equipment and outdoor gear', 5);

-- Insert Products (20 products - 4 per category)
INSERT INTO products (name, description, price, category_id) VALUES
-- Electronics (Category 1)
('Wireless Mouse', 'Ergonomic wireless mouse with 2.4GHz connection, 1600 DPI, 6 buttons, and long battery life', 29.99, 1),
('Mechanical Keyboard', 'RGB backlit mechanical keyboard with blue switches, perfect for gaming and typing', 89.99, 1),
('USB-C Hub', '7-in-1 USB-C hub with HDMI, USB 3.0, SD card reader, and PD charging', 45.50, 1),
('Wireless Headphones', 'Bluetooth 5.0 over-ear headphones with active noise cancellation and 30-hour battery', 149.99, 1),

-- Clothing (Category 2)
('Cotton T-Shirt', '100% cotton crew neck t-shirt, available in multiple colors', 24.99, 2),
('Denim Jeans', 'Classic fit denim jeans with 5-pocket styling', 59.99, 2),
('Hoodie', 'Comfortable fleece hoodie with kangaroo pocket', 44.99, 2),
('Running Shoes', 'Lightweight running shoes with breathable mesh upper', 79.99, 2),

-- Books (Category 3)
('JavaScript: The Good Parts', 'Essential guide to JavaScript best practices by Douglas Crockford', 29.99, 3),
('Clean Code', 'A handbook of agile software craftsmanship by Robert C. Martin', 39.99, 3),
('Design Patterns', 'Elements of reusable object-oriented software', 54.99, 3),
('The Pragmatic Programmer', 'Your journey to mastery, 20th Anniversary Edition', 44.99, 3),

-- Home & Kitchen (Category 4)
('Coffee Maker', '12-cup programmable coffee maker with auto-brew timer', 79.99, 4),
('Blender', 'High-performance blender with 1000W motor and 6 speeds', 99.99, 4),
('Non-Stick Cookware Set', '10-piece non-stick cookware set with glass lids', 129.99, 4),
('Air Fryer', '5.8-quart digital air fryer with 8 preset cooking functions', 89.99, 4),

-- Sports & Outdoors (Category 5)
('Yoga Mat', 'Premium eco-friendly yoga mat with carrying strap', 34.99, 5),
('Dumbbell Set', 'Adjustable dumbbell set with 5-50 lbs weight range', 199.99, 5),
('Camping Tent', '4-person waterproof camping tent with easy setup', 149.99, 5),
('Bicycle Helmet', 'Lightweight bicycle helmet with adjustable fit and ventilation', 49.99, 5);

