-- Create accounts, operation_types and transactions
CREATE TABLE IF NOT EXISTS accounts (
  id SERIAL PRIMARY KEY,
  account_id INT UNIQUE,
  document_number VARCHAR(64) NOT NULL
);

CREATE TABLE IF NOT EXISTS operation_types (
  id SERIAL PRIMARY KEY,
  operation_type_id INT UNIQUE,
  description VARCHAR(255) NOT NULL
);

CREATE TABLE IF NOT EXISTS transactions (
  id SERIAL PRIMARY KEY,
  transaction_id INT UNIQUE,
  account_id INT NOT NULL REFERENCES accounts(account_id),
  operation_type_id INT NOT NULL REFERENCES operation_types(operation_type_id),
  amount NUMERIC(12,2) NOT NULL,
  event_date TIMESTAMP NOT NULL
);

