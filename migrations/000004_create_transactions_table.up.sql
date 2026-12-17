CREATE TABLE transactions (
  id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  user_id INT NOT NULL REFERENCES users(id),
  order_number VARCHAR(50) NOT NULL,
  diff BIGINT NOT NULL CHECK (diff > 0),
  type VARCHAR(10) NOT NULL CHECK (type IN ('accrual', 'withdrawal')),
  processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE(order_number, type)
);

CREATE INDEX idx_transactions_user_id_type_processed_at
ON transactions(user_id, type, processed_at);
