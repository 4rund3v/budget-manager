-- +goose Up
ALTER TABLE investments
    -- The yearly growth the user expects, in hundredths of a percent, for projections.
    ADD COLUMN expected_return INTEGER NOT NULL DEFAULT 0 CHECK (expected_return BETWEEN 0 AND 3000),
    -- True if interest is added to the balance, as with PPF, and not part of a market value.
    ADD COLUMN pays_interest BOOLEAN NOT NULL DEFAULT false;
UPDATE investments i SET expected_return = g.expected_return
FROM goals g WHERE g.id = i.goal_id AND g.expected_return > 0;
ALTER TABLE goals DROP COLUMN expected_return;

-- Interest raises what an investment is worth, but is not money put in.
ALTER TABLE contributions
    ADD COLUMN interest BOOLEAN NOT NULL DEFAULT false,
    ADD CHECK (NOT interest OR (person_id IS NULL AND NOT opening));

-- +goose Down
DELETE FROM contributions WHERE interest;
ALTER TABLE contributions DROP COLUMN interest;
ALTER TABLE goals ADD COLUMN expected_return INTEGER NOT NULL DEFAULT 0 CHECK (expected_return BETWEEN 0 AND 3000);
ALTER TABLE investments DROP COLUMN expected_return, DROP COLUMN pays_interest;
