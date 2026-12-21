-- Northwind shop
CREATE TABLE customers (
  id SERIAL PRIMARY KEY,
  email VARCHAR(200) NOT NULL UNIQUE,
  name TEXT
);
CREATE TABLE orders (
  id BIGINT NOT NULL,
  customer_id INTEGER NOT NULL REFERENCES customers(id),
  placed_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  total NUMERIC(10, 2),
  PRIMARY KEY (id)
);
CREATE TABLE line_items (
  order_id BIGINT NOT NULL,
  sku TEXT NOT NULL,
  qty INT CHECK (qty > 0),
  CONSTRAINT pk_li PRIMARY KEY (order_id, sku),
  CONSTRAINT fk_li FOREIGN KEY (order_id) REFERENCES orders (id)
);
CREATE INDEX idx_orders_customer ON orders(customer_id);
