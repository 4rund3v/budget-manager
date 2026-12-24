-- +goose Up
-- Whose money the goal's investments are. Null means the ledger's owner.
ALTER TABLE goals
    ADD COLUMN person_id BIGINT,
    ADD FOREIGN KEY (ledger_id, person_id) REFERENCES people (ledger_id, id);

-- +goose Down
ALTER TABLE goals DROP COLUMN person_id;
