-- +goose Up
CREATE TABLE goals (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ledger_id     BIGINT NOT NULL REFERENCES ledgers,
    name          TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
    target_amount BIGINT CHECK (target_amount > 0),
    target_date   DATE,
    -- How often the plan repeats. Null means there is no plan.
    frequency     TEXT CHECK (frequency IN ('monthly', 'yearly')),
    UNIQUE (ledger_id, id),
    UNIQUE (ledger_id, name)
);

-- The planned saving from a period onwards, or for one period only.
CREATE TABLE goal_targets (
    ledger_id BIGINT NOT NULL,
    goal_id   BIGINT NOT NULL,
    starts_on DATE NOT NULL CHECK (extract(day FROM starts_on) = 1),
    once      BOOLEAN NOT NULL,
    amount    BIGINT NOT NULL CHECK (amount BETWEEN 0 AND 1000000000),
    -- ledger_id is part of the key so that replacing a row can never reach another ledger.
    PRIMARY KEY (ledger_id, goal_id, starts_on, once),
    FOREIGN KEY (ledger_id, goal_id) REFERENCES goals (ledger_id, id) ON DELETE CASCADE
);

CREATE TABLE investments (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ledger_id        BIGINT NOT NULL REFERENCES ledgers,
    goal_id          BIGINT NOT NULL,
    name             TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
    platform         TEXT NOT NULL DEFAULT '' CHECK (length(platform) <= 60),
    -- What had been put in, and what it was worth, when tracking began.
    opened_on        DATE NOT NULL,
    opening_invested BIGINT NOT NULL CHECK (opening_invested >= 0),
    opening_value    BIGINT NOT NULL CHECK (opening_value >= 0),
    archived         BOOLEAN NOT NULL DEFAULT false,
    UNIQUE (ledger_id, id),
    UNIQUE (ledger_id, name),
    FOREIGN KEY (ledger_id, goal_id) REFERENCES goals (ledger_id, id)
);
CREATE INDEX investments_goal ON investments (goal_id);

CREATE TABLE investment_values (
    ledger_id     BIGINT NOT NULL,
    investment_id BIGINT NOT NULL,
    valued_on     DATE NOT NULL,
    value         BIGINT NOT NULL CHECK (value >= 0),
    PRIMARY KEY (ledger_id, investment_id, valued_on),
    FOREIGN KEY (ledger_id, investment_id) REFERENCES investments (ledger_id, id) ON DELETE CASCADE
);

-- Money that reached an investment without passing through an account here: from another
-- person, or from salary before it is paid, as with EPF when person_id is null.
CREATE TABLE contributions (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ledger_id      BIGINT NOT NULL REFERENCES ledgers,
    investment_id  BIGINT NOT NULL,
    person_id      BIGINT,
    amount         BIGINT NOT NULL CHECK (amount BETWEEN 1 AND 1000000000),
    contributed_on DATE NOT NULL,
    note           TEXT NOT NULL DEFAULT '' CHECK (length(note) <= 500),
    client_key     UUID NOT NULL,
    UNIQUE (ledger_id, client_key),
    FOREIGN KEY (ledger_id, investment_id) REFERENCES investments (ledger_id, id),
    FOREIGN KEY (ledger_id, person_id) REFERENCES people (ledger_id, id)
);
CREATE INDEX contributions_investment ON contributions (ledger_id, investment_id);

ALTER TABLE entries
    ADD COLUMN investment_id BIGINT,
    ADD FOREIGN KEY (ledger_id, investment_id) REFERENCES investments (ledger_id, id),
    DROP CONSTRAINT entries_kind_check,
    ADD CONSTRAINT entries_kind_check CHECK (
        kind IN ('income', 'expense', 'cashback', 'transfer', 'adjustment', 'saving', 'withdrawal')),
    ADD CHECK ((kind IN ('saving', 'withdrawal')) = (investment_id IS NOT NULL)),
    ADD CHECK (investment_id IS NULL OR category_id IS NULL);
CREATE INDEX entries_investment ON entries (ledger_id, investment_id) WHERE investment_id IS NOT NULL;

ALTER TABLE recurring_rules
    ADD COLUMN investment_id BIGINT,
    ALTER COLUMN category_id DROP NOT NULL,
    ADD FOREIGN KEY (ledger_id, investment_id) REFERENCES investments (ledger_id, id),
    DROP CONSTRAINT recurring_rules_kind_check,
    ADD CONSTRAINT recurring_rules_kind_check CHECK (kind IN ('income', 'expense', 'saving')),
    ADD CHECK ((kind = 'saving') = (investment_id IS NOT NULL)),
    ADD CHECK ((kind = 'saving') = (category_id IS NULL));

CREATE OR REPLACE VIEW account_balances AS
SELECT a.id AS account_id, a.ledger_id,
    (a.opening_balance
        + COALESCE((SELECT sum(CASE WHEN kind IN ('expense', 'transfer', 'saving') THEN -amount ELSE amount END)
            FROM entries WHERE account_id = a.id AND occurred_on >= a.opened_on), 0)
        + COALESCE((SELECT sum(amount) FROM entries
            WHERE to_account_id = a.id AND occurred_on >= a.opened_on), 0))::BIGINT AS balance
FROM accounts a;

CREATE OR REPLACE VIEW monthly_totals AS
SELECT ledger_id, budget_month,
    COALESCE(sum(amount) FILTER (WHERE kind = 'income'), 0)::BIGINT AS income,
    COALESCE(sum(CASE kind WHEN 'expense' THEN amount WHEN 'cashback' THEN -amount END), 0)::BIGINT AS expense,
    COALESCE(sum(CASE kind WHEN 'saving' THEN amount WHEN 'withdrawal' THEN -amount END), 0)::BIGINT AS saved
FROM entries
GROUP BY ledger_id, budget_month;

-- +goose Down
-- Fails if any savings are recorded, rather than deleting them.
DROP VIEW monthly_totals, account_balances;
ALTER TABLE recurring_rules DROP COLUMN investment_id, ALTER COLUMN category_id SET NOT NULL,
    DROP CONSTRAINT recurring_rules_kind_check,
    ADD CONSTRAINT recurring_rules_kind_check CHECK (kind IN ('income', 'expense'));
ALTER TABLE entries DROP COLUMN investment_id, DROP CONSTRAINT entries_kind_check,
    ADD CONSTRAINT entries_kind_check CHECK (kind IN ('income', 'expense', 'cashback', 'transfer', 'adjustment'));
DROP TABLE contributions, investment_values, investments, goal_targets, goals;
CREATE VIEW account_balances AS
SELECT a.id AS account_id, a.ledger_id,
    (a.opening_balance
        + COALESCE((SELECT sum(CASE WHEN kind IN ('expense', 'transfer') THEN -amount ELSE amount END)
            FROM entries WHERE account_id = a.id AND occurred_on >= a.opened_on), 0)
        + COALESCE((SELECT sum(amount) FROM entries
            WHERE to_account_id = a.id AND occurred_on >= a.opened_on), 0))::BIGINT AS balance
FROM accounts a;
CREATE VIEW monthly_totals AS
SELECT ledger_id, budget_month,
    COALESCE(sum(amount) FILTER (WHERE kind = 'income'), 0)::BIGINT AS income,
    COALESCE(sum(CASE kind WHEN 'expense' THEN amount WHEN 'cashback' THEN -amount END), 0)::BIGINT AS expense
FROM entries
GROUP BY ledger_id, budget_month;
