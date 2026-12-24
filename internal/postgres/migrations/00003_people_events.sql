-- +goose Up
CREATE TABLE people (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ledger_id       BIGINT NOT NULL REFERENCES ledgers,
    name            TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
    -- Owed before tracking began. Positive means they owe the user.
    opening_balance BIGINT NOT NULL DEFAULT 0,
    UNIQUE (ledger_id, id),
    UNIQUE (ledger_id, name)
);

CREATE TABLE events (
    id        BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ledger_id BIGINT NOT NULL REFERENCES ledgers,
    name      TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
    starts_on DATE NOT NULL,
    ends_on   DATE CHECK (ends_on >= starts_on),
    UNIQUE (ledger_id, id),
    UNIQUE (ledger_id, name)
);

-- Entries in a loan category name the person who lent or borrowed.
ALTER TABLE categories ADD COLUMN is_loan BOOLEAN NOT NULL DEFAULT false;
UPDATE categories SET is_loan = true
WHERE name IN ('Lent', 'Loan I repaid', 'Borrowed', 'Loan returned to me');

ALTER TABLE entries
    ADD COLUMN person_id BIGINT,
    ADD COLUMN event_id BIGINT,
    ADD FOREIGN KEY (ledger_id, person_id) REFERENCES people (ledger_id, id),
    ADD FOREIGN KEY (ledger_id, event_id) REFERENCES events (ledger_id, id),
    ADD CHECK (person_id IS NULL OR kind IN ('income', 'expense'));
CREATE INDEX entries_person ON entries (person_id) WHERE person_id IS NOT NULL;
CREATE INDEX entries_event ON entries (event_id) WHERE event_id IS NOT NULL;

-- Money given to a person raises what they owe, and money received lowers it.
CREATE VIEW person_balances AS
SELECT p.id AS person_id, p.ledger_id,
    (p.opening_balance + COALESCE((
        SELECT sum(CASE kind WHEN 'expense' THEN amount ELSE -amount END)
        FROM entries WHERE person_id = p.id), 0))::BIGINT AS balance
FROM people p;

CREATE VIEW event_totals AS
SELECT ledger_id, event_id,
    COALESCE(sum(amount) FILTER (WHERE kind = 'income'), 0)::BIGINT AS income,
    COALESCE(sum(CASE kind WHEN 'expense' THEN amount WHEN 'cashback' THEN -amount END), 0)::BIGINT AS expense
FROM entries WHERE event_id IS NOT NULL
GROUP BY ledger_id, event_id;

CREATE VIEW event_spending AS
SELECT e.ledger_id, e.event_id, e.category_id, COALESCE(c.name, 'Cashback') AS name,
    sum(CASE e.kind WHEN 'expense' THEN e.amount ELSE -e.amount END)::BIGINT AS amount
FROM entries e LEFT JOIN categories c ON c.id = e.category_id
WHERE e.event_id IS NOT NULL AND e.kind IN ('expense', 'cashback')
GROUP BY e.ledger_id, e.event_id, e.category_id, c.name;

-- +goose Down
DROP VIEW event_spending, event_totals, person_balances;
ALTER TABLE entries DROP COLUMN person_id, DROP COLUMN event_id;
ALTER TABLE categories DROP COLUMN is_loan;
DROP TABLE events, people;
