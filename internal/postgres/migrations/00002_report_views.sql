-- +goose Up
-- The opening balance already includes anything dated before the account was opened here.
CREATE VIEW account_balances AS
SELECT a.id AS account_id, a.ledger_id,
    (a.opening_balance
        + COALESCE((SELECT sum(CASE WHEN kind IN ('expense', 'transfer') THEN -amount ELSE amount END)
            FROM entries WHERE account_id = a.id AND occurred_on >= a.opened_on), 0)
        + COALESCE((SELECT sum(amount) FROM entries WHERE to_account_id = a.id AND occurred_on >= a.opened_on), 0))::BIGINT AS balance
FROM accounts a;

-- Expenses less cashback. Cashback without a category has a null category_id.
CREATE VIEW category_spending AS
SELECT e.ledger_id, e.budget_month, e.category_id, COALESCE(c.name, 'Cashback') AS name,
    sum(CASE e.kind WHEN 'expense' THEN e.amount ELSE -e.amount END)::BIGINT AS amount
FROM entries e LEFT JOIN categories c ON c.id = e.category_id
WHERE e.kind IN ('expense', 'cashback')
GROUP BY e.ledger_id, e.budget_month, e.category_id, c.name;

CREATE VIEW monthly_totals AS
SELECT ledger_id, budget_month,
    COALESCE(sum(amount) FILTER (WHERE kind = 'income'), 0)::BIGINT AS income,
    COALESCE(sum(CASE kind WHEN 'expense' THEN amount WHEN 'cashback' THEN -amount END), 0)::BIGINT AS expense
FROM entries
GROUP BY ledger_id, budget_month;

-- +goose Down
DROP VIEW monthly_totals, category_spending, account_balances;
