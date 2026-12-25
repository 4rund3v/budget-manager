-- +goose Up
-- A category can be part of another one, such as Bakery in Food. There are two levels.
ALTER TABLE categories
    ADD COLUMN parent_id BIGINT CHECK (parent_id <> id),
    ADD FOREIGN KEY (ledger_id, parent_id, kind) REFERENCES categories (ledger_id, id, kind);
CREATE INDEX categories_parent ON categories (parent_id) WHERE parent_id IS NOT NULL;

INSERT INTO categories (ledger_id, name, kind)
SELECT ledger_id, 'Food', 'expense' FROM categories WHERE kind = 'expense' AND name = 'Food outside'
ON CONFLICT DO NOTHING;
UPDATE categories c SET parent_id = food.id
FROM categories food
WHERE food.ledger_id = c.ledger_id AND food.kind = 'expense' AND food.name = 'Food'
    AND c.kind = 'expense' AND lower(c.name) IN ('food outside', 'bakery');

-- +goose Down
DROP INDEX categories_parent;
ALTER TABLE categories DROP COLUMN parent_id;
