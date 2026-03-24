CREATE TABLE clients (
    id TEXT PRIMARY KEY,
    full_name TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    birth_date TIMESTAMP NOT NULL,
    country TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL
);

CREATE TABLE banks (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('PRIVATE', 'GOVERNMENT'))
);

CREATE TABLE credits (
    id TEXT PRIMARY KEY,
    client_id TEXT NOT NULL REFERENCES clients(id),
    bank_id TEXT NOT NULL REFERENCES banks(id),
    min_payment NUMERIC(12,2) NOT NULL,
    max_payment NUMERIC(12,2) NOT NULL,
    term_months INT NOT NULL,
    credit_type TEXT NOT NULL CHECK (credit_type IN ('AUTO', 'MORTGAGE', 'COMMERCIAL')),
    created_at TIMESTAMP NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED'))
);

CREATE INDEX idx_credits_client_id ON credits(client_id);
CREATE INDEX idx_credits_bank_id ON credits(bank_id);
