-- Create accounts, operation_types and transactions
CREATE TABLE IF NOT EXISTS accounts (
  account_id SERIAL PRIMARY KEY,
  document_number VARCHAR(64) NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS operation_types (
  id INT PRIMARY KEY,
  description VARCHAR(255) NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS transactions (
  transaction_id SERIAL PRIMARY KEY,
  account_id INT NOT NULL REFERENCES accounts(account_id),
  operation_type_id INT NOT NULL REFERENCES operation_types(id),
  amount NUMERIC(12,2) NOT NULL,
  event_date TIMESTAMP NOT NULL
);

INSERT INTO operation_types (id, description) VALUES (1, 'PURCHASE'), (2, 'INSTALLMENT_PURCHASE'), (3, 'WITHDRAWAL'), (4, 'PAYMENT') ON CONFLICT (id) DO UPDATE SET description = EXCLUDED.description;

