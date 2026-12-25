-- +goose Up
-- The yearly growth the user expects, in hundredths of a percent, for projections.
ALTER TABLE goals ADD COLUMN expected_return INTEGER NOT NULL DEFAULT 0 CHECK (expected_return BETWEEN 0 AND 3000);

-- Spending that came from recurring items, such as rent and insurance.
CREATE VIEW recurring_spending AS
SELECT e.ledger_id, e.budget_month, sum(e.amount)::BIGINT AS amount
FROM entries e
WHERE e.kind = 'expense' AND EXISTS (SELECT FROM recurring_occurrences o WHERE o.entry_id = e.id)
GROUP BY e.ledger_id, e.budget_month;
CREATE INDEX recurring_occurrences_entry ON recurring_occurrences (entry_id);

-- +goose Down
DROP INDEX recurring_occurrences_entry;
DROP VIEW recurring_spending;
ALTER TABLE goals DROP COLUMN expected_return;
