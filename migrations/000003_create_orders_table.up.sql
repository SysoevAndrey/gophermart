CREATE TABLE orders (
  id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  user_id INT NOT NULL REFERENCES users(id),
  number VARCHAR(50) NOT NULL UNIQUE,
  status VARCHAR(10) NOT NULL DEFAULT 'NEW' CHECK (status IN ('NEW', 'PROCESSING', 'INVALID', 'PROCESSED')),
  uploaded_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_orders_user_id_uploaded_at 
ON orders(user_id, uploaded_at);

CREATE INDEX idx_orders_status
ON orders(status)
WHERE status IN ('NEW', 'PROCESSING');
