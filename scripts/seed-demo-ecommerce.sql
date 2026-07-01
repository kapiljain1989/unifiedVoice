-- Demo e-commerce database for testing Text-to-SQL

CREATE TABLE customers (
    id SERIAL PRIMARY KEY,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    phone VARCHAR(20),
    city VARCHAR(100),
    state VARCHAR(50),
    country VARCHAR(50) DEFAULT 'US',
    loyalty_tier VARCHAR(20) DEFAULT 'bronze',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    category VARCHAR(100) NOT NULL,
    price DECIMAL(10,2) NOT NULL,
    cost DECIMAL(10,2) NOT NULL,
    stock_quantity INT DEFAULT 0,
    sku VARCHAR(50) UNIQUE NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    customer_id INT REFERENCES customers(id),
    order_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    total_amount DECIMAL(10,2) NOT NULL,
    discount_amount DECIMAL(10,2) DEFAULT 0,
    shipping_address TEXT,
    payment_method VARCHAR(50),
    tracking_number VARCHAR(100)
);

CREATE TABLE order_items (
    id SERIAL PRIMARY KEY,
    order_id INT REFERENCES orders(id),
    product_id INT REFERENCES products(id),
    quantity INT NOT NULL,
    unit_price DECIMAL(10,2) NOT NULL,
    subtotal DECIMAL(10,2) NOT NULL
);

CREATE TABLE support_tickets (
    id SERIAL PRIMARY KEY,
    customer_id INT REFERENCES customers(id),
    order_id INT REFERENCES orders(id),
    subject VARCHAR(255) NOT NULL,
    description TEXT,
    status VARCHAR(20) DEFAULT 'open',
    priority VARCHAR(10) DEFAULT 'medium',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    resolved_at TIMESTAMPTZ
);

-- Seed customers
INSERT INTO customers (first_name, last_name, email, phone, city, state, loyalty_tier, created_at) VALUES
('Alice', 'Johnson', 'alice@example.com', '555-0101', 'San Francisco', 'CA', 'gold', '2024-01-15'),
('Bob', 'Smith', 'bob@example.com', '555-0102', 'New York', 'NY', 'silver', '2024-02-20'),
('Carol', 'Williams', 'carol@example.com', '555-0103', 'Chicago', 'IL', 'bronze', '2024-03-10'),
('David', 'Brown', 'david@example.com', '555-0104', 'Austin', 'TX', 'gold', '2024-01-05'),
('Eve', 'Davis', 'eve@example.com', '555-0105', 'Seattle', 'WA', 'platinum', '2023-11-20'),
('Frank', 'Miller', 'frank@example.com', '555-0106', 'Denver', 'CO', 'bronze', '2024-04-01'),
('Grace', 'Wilson', 'grace@example.com', '555-0107', 'Portland', 'OR', 'silver', '2024-02-14'),
('Henry', 'Moore', 'henry@example.com', '555-0108', 'Miami', 'FL', 'gold', '2024-01-25'),
('Iris', 'Taylor', 'iris@example.com', '555-0109', 'Boston', 'MA', 'bronze', '2024-05-12'),
('Jack', 'Anderson', 'jack@example.com', '555-0110', 'Los Angeles', 'CA', 'silver', '2024-03-30');

-- Seed products
INSERT INTO products (name, category, price, cost, stock_quantity, sku) VALUES
('Wireless Headphones Pro', 'Electronics', 149.99, 65.00, 234, 'WHP-001'),
('USB-C Hub 7-in-1', 'Electronics', 49.99, 18.00, 567, 'UCH-002'),
('Ergonomic Keyboard', 'Electronics', 129.99, 52.00, 189, 'EKB-003'),
('Standing Desk Mat', 'Office', 39.99, 12.00, 445, 'SDM-004'),
('LED Desk Lamp', 'Office', 59.99, 22.00, 312, 'LDL-005'),
('Noise Cancelling Earbuds', 'Electronics', 89.99, 35.00, 678, 'NCE-006'),
('Laptop Stand Aluminum', 'Office', 69.99, 28.00, 234, 'LSA-007'),
('Mechanical Mouse', 'Electronics', 79.99, 30.00, 456, 'MMO-008'),
('Webcam 4K', 'Electronics', 119.99, 48.00, 167, 'WC4-009'),
('Desk Organizer', 'Office', 29.99, 8.00, 890, 'DOR-010'),
('Bluetooth Speaker', 'Electronics', 69.99, 25.00, 345, 'BTS-011'),
('Monitor Light Bar', 'Office', 44.99, 16.00, 278, 'MLB-012');

-- Seed orders (mix of dates, statuses, payment methods)
INSERT INTO orders (customer_id, order_date, status, total_amount, discount_amount, payment_method, tracking_number) VALUES
(1, '2024-06-01', 'delivered', 199.98, 0, 'credit_card', 'TRK001'),
(2, '2024-06-03', 'delivered', 49.99, 0, 'paypal', 'TRK002'),
(1, '2024-06-10', 'delivered', 129.99, 10.00, 'credit_card', 'TRK003'),
(3, '2024-06-15', 'shipped', 259.97, 0, 'credit_card', 'TRK004'),
(4, '2024-06-18', 'delivered', 89.99, 5.00, 'debit_card', 'TRK005'),
(5, '2024-06-20', 'delivered', 349.97, 20.00, 'credit_card', 'TRK006'),
(2, '2024-06-22', 'processing', 79.99, 0, 'paypal', NULL),
(6, '2024-06-25', 'pending', 119.98, 0, 'credit_card', NULL),
(7, '2024-06-26', 'delivered', 199.98, 15.00, 'credit_card', 'TRK009'),
(8, '2024-06-27', 'shipped', 149.99, 0, 'debit_card', 'TRK010'),
(3, '2024-06-28', 'processing', 69.99, 0, 'credit_card', NULL),
(9, '2024-06-29', 'pending', 89.99, 0, 'paypal', NULL),
(10, '2024-06-30', 'pending', 179.98, 10.00, 'credit_card', NULL),
(5, '2024-07-01', 'delivered', 129.99, 0, 'credit_card', 'TRK014'),
(4, '2024-07-02', 'delivered', 219.98, 0, 'debit_card', 'TRK015'),
(1, '2024-07-05', 'shipped', 69.99, 0, 'credit_card', 'TRK016'),
(8, '2024-07-06', 'processing', 159.98, 0, 'credit_card', NULL),
(2, '2024-07-08', 'delivered', 249.98, 25.00, 'paypal', 'TRK018'),
(6, '2024-07-10', 'pending', 39.99, 0, 'credit_card', NULL),
(7, '2024-07-12', 'delivered', 299.97, 0, 'credit_card', 'TRK020');

-- Seed order items
INSERT INTO order_items (order_id, product_id, quantity, unit_price, subtotal) VALUES
(1, 1, 1, 149.99, 149.99), (1, 2, 1, 49.99, 49.99),
(2, 2, 1, 49.99, 49.99),
(3, 3, 1, 129.99, 129.99),
(4, 1, 1, 149.99, 149.99), (4, 6, 1, 89.99, 89.99), (4, 10, 1, 29.99, 29.99),
(5, 6, 1, 89.99, 89.99),
(6, 1, 1, 149.99, 149.99), (6, 3, 1, 129.99, 129.99), (6, 5, 1, 59.99, 59.99),
(7, 8, 1, 79.99, 79.99),
(8, 5, 1, 59.99, 59.99), (8, 4, 1, 39.99, 39.99), (8, 10, 1, 29.99, 29.99),
(9, 1, 1, 149.99, 149.99), (9, 2, 1, 49.99, 49.99),
(10, 1, 1, 149.99, 149.99),
(11, 7, 1, 69.99, 69.99),
(12, 6, 1, 89.99, 89.99),
(13, 8, 1, 79.99, 79.99), (13, 11, 1, 69.99, 69.99), (13, 10, 1, 29.99, 29.99),
(14, 3, 1, 129.99, 129.99),
(15, 9, 1, 119.99, 119.99), (15, 12, 1, 44.99, 44.99), (15, 2, 1, 49.99, 49.99),
(16, 7, 1, 69.99, 69.99),
(17, 1, 1, 149.99, 149.99), (17, 10, 1, 29.99, 29.99),
(18, 3, 1, 129.99, 129.99), (18, 9, 1, 119.99, 119.99),
(19, 4, 1, 39.99, 39.99),
(20, 1, 1, 149.99, 149.99), (20, 3, 1, 129.99, 129.99), (20, 10, 1, 29.99, 29.99);

-- Seed support tickets
INSERT INTO support_tickets (customer_id, order_id, subject, description, status, priority, created_at, resolved_at) VALUES
(2, 2, 'Missing USB-C port', 'Hub only has 6 ports instead of 7', 'resolved', 'high', '2024-06-05', '2024-06-07'),
(3, 4, 'Shipping delay', 'Order has been in transit for 10 days', 'open', 'medium', '2024-06-25', NULL),
(1, 3, 'Keyboard key sticking', 'The Enter key sticks after a week of use', 'resolved', 'medium', '2024-06-20', '2024-06-22'),
(5, 6, 'Wrong color received', 'Ordered black headphones, received white', 'resolved', 'high', '2024-06-25', '2024-06-28'),
(8, 10, 'Delivery question', 'When will my order arrive?', 'open', 'low', '2024-06-28', NULL),
(6, 8, 'Refund request', 'Would like to cancel and get a refund', 'open', 'high', '2024-06-27', NULL),
(9, 12, 'Product not as described', 'Earbuds noise cancellation not working', 'open', 'high', '2024-07-01', NULL);
