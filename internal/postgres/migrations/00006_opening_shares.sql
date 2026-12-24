-- +goose Up
-- True for someone's share of the opening amount. It explains the total and does not add to it.
ALTER TABLE contributions ADD COLUMN opening BOOLEAN NOT NULL DEFAULT false;

-- +goose Down
DELETE FROM contributions WHERE opening;
ALTER TABLE contributions DROP COLUMN opening;
