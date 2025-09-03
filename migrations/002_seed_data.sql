INSERT INTO categories (name, slug)
VALUES ('T-Shirts', 't-shirts'), ('Hoodies', 'hoodies');

INSERT INTO products (name, slug, description, price, stock, category_id)
VALUES ('Classic Tee', 'classic-tee', 'A simple classic t-shirt', 499.00, 50, 1),
       ('Oversized Hoodie', 'oversized-hoodie', 'Warm and cozy hoodie', 1299.00, 30, 2);
