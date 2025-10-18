CREATE TABLE users (
   id SERIAL PRIMARY KEY,
   name TEXT NOT NULL,
   email TEXT UNIQUE NOT NULL,
   balance NUMERIC DEFAULT 0
);
INSERT INTO users (name, email, balance) VALUES
('Alice', 'alice@example.com', 100.00),
('Bob', 'bob@example.com', 50.00),
('Charlie', 'charlie@example.com', 200.00);
