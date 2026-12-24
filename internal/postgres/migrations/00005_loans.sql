-- +goose Up
CREATE TABLE loans (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ledger_id        BIGINT NOT NULL REFERENCES ledgers,
    name             TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
    lender           TEXT NOT NULL DEFAULT '' CHECK (length(lender) <= 60),
    -- Yearly rate in hundredths of a percent, so 1050 is 10.5%.
    rate             INTEGER NOT NULL CHECK (rate BETWEEN 0 AND 10000),
    payment          BIGINT NOT NULL CHECK (payment BETWEEN 1 AND 1000000000),
    every_months     SMALLINT NOT NULL CHECK (every_months BETWEEN 1 AND 12),
    first_payment_on DATE NOT NULL,
    UNIQUE (ledger_id, id),
    UNIQUE (ledger_id, name)
);

-- Education loans are often paid out in stages.
CREATE TABLE loan_disbursements (
    ledger_id BIGINT NOT NULL,
    loan_id   BIGINT NOT NULL,
    paid_on   DATE NOT NULL,
    amount    BIGINT NOT NULL CHECK (amount BETWEEN 1 AND 1000000000),
    PRIMARY KEY (ledger_id, loan_id, paid_on),
    FOREIGN KEY (ledger_id, loan_id) REFERENCES loans (ledger_id, id) ON DELETE CASCADE
);

ALTER TABLE entries
    ADD COLUMN loan_id BIGINT,
    ADD FOREIGN KEY (ledger_id, loan_id) REFERENCES loans (ledger_id, id),
    ADD CHECK (loan_id IS NULL OR kind = 'expense');
CREATE INDEX entries_loan ON entries (ledger_id, loan_id) WHERE loan_id IS NOT NULL;

ALTER TABLE recurring_rules
    ADD COLUMN loan_id BIGINT,
    ADD FOREIGN KEY (ledger_id, loan_id) REFERENCES loans (ledger_id, id),
    ADD CHECK (loan_id IS NULL OR kind = 'expense');

INSERT INTO categories (ledger_id, name, kind) SELECT id, 'Loan repayment', 'expense' FROM ledgers
ON CONFLICT DO NOTHING;

-- +goose Down
ALTER TABLE recurring_rules DROP COLUMN loan_id;
ALTER TABLE entries DROP COLUMN loan_id;
DROP TABLE loan_disbursements, loans;
