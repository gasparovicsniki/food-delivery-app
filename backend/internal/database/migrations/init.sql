CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS suppliers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    address VARCHAR(500),
    phone VARCHAR(20),
    working_hours VARCHAR(100),
    image_url VARCHAR(500),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    image_url VARCHAR(500)
);

CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    price DECIMAL(10,2) NOT NULL,
    image_url VARCHAR(255),
    supplier_id INTEGER REFERENCES suppliers(id),
    category_id INTEGER REFERENCES categories(id),
    is_available BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS cart_items (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id),
    product_id INTEGER REFERENCES products(id),
    quantity INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, product_id)
);

CREATE TABLE IF NOT EXISTS orders (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id),
    total_amount DECIMAL(10,2) NOT NULL,
    delivery_address VARCHAR(500) NOT NULL,
    contact_phone VARCHAR(20) NOT NULL,
    status VARCHAR(50) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS order_items (
    id SERIAL PRIMARY KEY,
    order_id INTEGER REFERENCES orders(id),
    product_id INTEGER REFERENCES products(id),
    quantity INTEGER NOT NULL,
    price DECIMAL(10,2) NOT NULL
);

CREATE TABLE IF NOT EXISTS password_reset_tokens (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token VARCHAR(128) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    used BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_password_reset_tokens_token ON password_reset_tokens(token);

DO $$
BEGIN
    IF (SELECT COUNT(*) FROM suppliers) = 0 THEN
        INSERT INTO suppliers (name, description, address, phone, working_hours) VALUES
            ('Pizza Palace', 'Best pizza in town', '123 Main St', '+1234567890', '10:00-22:00'),
            ('Sushi Master', 'Fresh sushi daily', '456 Oak Ave', '+1234567891', '11:00-23:00'),
            ('Burger House', 'Gourmet burgers', '789 Pine Rd', '+1234567892', '9:00-21:00');
    END IF;

    IF (SELECT COUNT(*) FROM categories) = 0 THEN
        INSERT INTO categories (name, description) VALUES
            ('Pizza', 'Various pizza types'),
            ('Sushi', 'Japanese cuisine'),
            ('Burgers', 'American fast food'),
            ('Salads', 'Healthy options');
    END IF;

    IF (SELECT COUNT(*) FROM products) = 0 THEN
        INSERT INTO products (name, description, price, supplier_id, category_id) VALUES
            ('Margherita Pizza', 'Classic tomato and mozzarella', 12.99, 1, 1),
            ('Pepperoni Pizza', 'With pepperoni slices', 15.99, 1, 1),
            ('Salmon Roll', 'Fresh salmon sushi roll', 8.99, 2, 2),
            ('Tuna Roll', 'Fresh tuna sushi roll', 9.99, 2, 2),
            ('Classic Burger', 'Beef patty with lettuce and tomato', 11.99, 3, 3),
            ('Cheese Burger', 'With extra cheese', 13.99, 3, 3);
    END IF;
END $$;