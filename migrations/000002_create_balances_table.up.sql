CREATE TABLE balances (
  user_id INT PRIMARY KEY REFERENCES users(id),
  current BIGINT NOT NULL DEFAULT 0 CHECK (current >= 0),
  withdrawn BIGINT NOT NULL DEFAULT 0 CHECK (withdrawn >= 0)
);
