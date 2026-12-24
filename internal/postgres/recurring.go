package postgres

import (
	"context"
	"database/sql"
	"time"

	"budget-manager/internal/domain"
	"budget-manager/internal/postgres/models"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
)

const (
	statusPending = "pending"
	statusPosted  = "posted"
	statusSkipped = "skipped"
)

// CreateRecurringRule stores a rule with its first amount and returns its ID.
func (s *Store) CreateRecurringRule(ctx context.Context, r domain.RecurringRule) (int64, error) {
	row := fromRule(r)
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		if err := row.Insert(ctx, tx, boil.Infer()); err != nil {
			return err
		}
		for _, a := range r.Amounts {
			amount := models.RecurringAmount{RuleID: row.ID, EffectiveFrom: a.From, Amount: int64(a.Amount)}
			if err := amount.Insert(ctx, tx, boil.Infer()); err != nil {
				return err
			}
		}
		return nil
	})
	return row.ID, err
}

// UpdateRecurringRule replaces a rule's details. Its amount applies from its new start date,
// and amounts set for other dates stay.
func (s *Store) UpdateRecurringRule(ctx context.Context, r domain.RecurringRule) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		row := fromRule(r)
		c := models.RecurringRuleColumns
		changed, err := row.Update(ctx, tx, boil.Blacklist(c.ID, c.LedgerID, c.CreatedBy, c.Kind))
		if err := requireChange(changed, err); err != nil {
			return err
		}
		for _, a := range r.Amounts {
			if err := setAmount(ctx, tx, r.ID, a); err != nil {
				return err
			}
		}
		return nil
	})
}

// RecurringRules lists rules with their amounts. A ledgerID of 0 means every ledger.
func (s *Store) RecurringRules(ctx context.Context, ledgerID int64) ([]domain.RecurringRule, error) {
	query := []qm.QueryMod{
		qm.Load(models.RecurringRuleRels.RuleRecurringAmounts, qm.OrderBy("effective_from")),
		qm.OrderBy("name, id"),
	}
	if ledgerID != 0 {
		query = append(query, models.RecurringRuleWhere.LedgerID.EQ(ledgerID))
	}
	rows, err := models.RecurringRules(query...).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	rules := make([]domain.RecurringRule, len(rows))
	for i, r := range rows {
		rules[i] = toRule(r)
	}
	return rules, nil
}

// SetRecurringAmount sets a rule's amount from a date onwards.
func (s *Store) SetRecurringAmount(ctx context.Context, ruleID int64, a domain.AmountFrom) error {
	return translate(setAmount(ctx, s.db, ruleID, a))
}

func setAmount(ctx context.Context, db boil.ContextExecutor, ruleID int64, a domain.AmountFrom) error {
	row := models.RecurringAmount{RuleID: ruleID, EffectiveFrom: a.From, Amount: int64(a.Amount)}
	key := []string{models.RecurringAmountColumns.RuleID, models.RecurringAmountColumns.EffectiveFrom}
	return row.Upsert(ctx, db, true, key, boil.Whitelist(models.RecurringAmountColumns.Amount), boil.Infer())
}

// EndRecurringRule stops a rule after a date.
func (s *Store) EndRecurringRule(ctx context.Context, ruleID int64, endsOn time.Time) error {
	row := models.RecurringRule{ID: ruleID, EndsOn: null.TimeFrom(endsOn)}
	_, err := row.Update(ctx, s.db, boil.Whitelist(models.RecurringRuleColumns.EndsOn))
	return translate(err)
}

// HandledDates returns the due dates of a rule that already have an occurrence.
func (s *Store) HandledDates(ctx context.Context, ruleID int64) (map[time.Time]bool, error) {
	rows, err := models.RecurringOccurrences(models.RecurringOccurrenceWhere.RuleID.EQ(ruleID)).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	handled := make(map[time.Time]bool, len(rows))
	for _, r := range rows {
		handled[r.DueOn.UTC()] = true
	}
	return handled, nil
}

// AddPending records that an occurrence is waiting for confirmation.
func (s *Store) AddPending(ctx context.Context, o domain.Occurrence) error {
	row := models.RecurringOccurrence{RuleID: o.RuleID, DueOn: o.DueOn, Status: statusPending}
	return translate(row.Insert(ctx, s.db, boil.Infer()))
}

// PostOccurrence stores the entry for a new occurrence. Both are saved or neither is, and
// ErrDuplicate means the occurrence was handled already.
func (s *Store) PostOccurrence(ctx context.Context, ledgerID, userID int64, o domain.Occurrence, e domain.EntryRecord) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		row := models.RecurringOccurrence{RuleID: o.RuleID, DueOn: o.DueOn, Status: statusPosted}
		if err := row.Insert(ctx, tx, boil.Infer()); err != nil {
			return err
		}
		return linkEntry(ctx, tx, &row, ledgerID, userID, e)
	})
}

// ConfirmOccurrence stores the entry for a pending occurrence.
func (s *Store) ConfirmOccurrence(ctx context.Context, ledgerID, userID int64, o domain.Occurrence, e domain.EntryRecord) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		row, err := lockPending(ctx, tx, o)
		if err != nil {
			return err
		}
		row.Status = statusPosted
		return linkEntry(ctx, tx, row, ledgerID, userID, e)
	})
}

// SkipOccurrence marks a pending occurrence as not needed.
func (s *Store) SkipOccurrence(ctx context.Context, o domain.Occurrence) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		row, err := lockPending(ctx, tx, o)
		if err != nil {
			return err
		}
		row.Status = statusSkipped
		_, err = row.Update(ctx, tx, boil.Infer())
		return err
	})
}

// PendingOccurrences lists a ledger's occurrences that wait for confirmation, oldest first.
func (s *Store) PendingOccurrences(ctx context.Context, ledgerID int64) ([]domain.PendingItem, error) {
	rules, err := s.RecurringRules(ctx, ledgerID)
	if err != nil || len(rules) == 0 {
		return nil, err
	}
	byID := make(map[int64]domain.RecurringRule, len(rules))
	ids := make([]int64, len(rules))
	for i, r := range rules {
		byID[r.ID], ids[i] = r, r.ID
	}
	rows, err := models.RecurringOccurrences(
		models.RecurringOccurrenceWhere.RuleID.IN(ids),
		models.RecurringOccurrenceWhere.Status.EQ(statusPending),
		qm.OrderBy("due_on, rule_id"),
	).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	items := make([]domain.PendingItem, len(rows))
	for i, r := range rows {
		rule := byID[r.RuleID]
		items[i] = domain.PendingItem{
			Occurrence: domain.Occurrence{RuleID: r.RuleID, DueOn: r.DueOn},
			Name:       rule.Name, Expected: rule.AmountOn(r.DueOn),
		}
	}
	return items, nil
}

func lockPending(ctx context.Context, tx *sql.Tx, o domain.Occurrence) (*models.RecurringOccurrence, error) {
	return models.RecurringOccurrences(
		models.RecurringOccurrenceWhere.RuleID.EQ(o.RuleID),
		models.RecurringOccurrenceWhere.DueOn.EQ(o.DueOn),
		models.RecurringOccurrenceWhere.Status.EQ(statusPending),
		qm.For("UPDATE"),
	).One(ctx, tx)
}

func linkEntry(ctx context.Context, tx *sql.Tx, row *models.RecurringOccurrence, ledgerID, userID int64, e domain.EntryRecord) error {
	entry := models.Entry{LedgerID: ledgerID, CreatedBy: userID, ClientKey: e.ClientKey}
	applyEntry(&entry, e)
	if err := entry.Insert(ctx, tx, boil.Infer()); err != nil {
		return err
	}
	if err := audit(ctx, tx, userID, "create", nil, &entry); err != nil {
		return err
	}
	row.EntryID = null.Int64From(entry.ID)
	_, err := row.Update(ctx, tx, boil.Infer())
	return err
}

func fromRule(r domain.RecurringRule) models.RecurringRule {
	return models.RecurringRule{
		ID: r.ID, LedgerID: r.LedgerID, CreatedBy: r.CreatedBy, Name: r.Name, Kind: string(r.Kind),
		AccountID: r.AccountID, CategoryID: null.NewInt64(r.CategoryID, r.CategoryID != 0),
		InvestmentID: null.NewInt64(r.InvestmentID, r.InvestmentID != 0), LoanID: null.NewInt64(r.LoanID, r.LoanID != 0),
		EveryMonths: int16(r.EveryMonths), //nolint:gosec // validated as 1 to 12
		StartsOn:    r.StartsOn, EndsOn: null.TimeFromPtr(r.EndsOn), AutoPost: r.AutoPost,
	}
}

func toRule(r *models.RecurringRule) domain.RecurringRule {
	rule := domain.RecurringRule{
		ID: r.ID, LedgerID: r.LedgerID, CreatedBy: r.CreatedBy, Name: r.Name, Kind: domain.EntryKind(r.Kind),
		AccountID: r.AccountID, CategoryID: r.CategoryID.Int64, InvestmentID: r.InvestmentID.Int64, LoanID: r.LoanID.Int64, EveryMonths: int(r.EveryMonths),
		StartsOn: r.StartsOn, EndsOn: r.EndsOn.Ptr(), AutoPost: r.AutoPost,
	}
	for _, a := range r.R.GetRuleRecurringAmounts() {
		rule.Amounts = append(rule.Amounts, domain.AmountFrom{From: a.EffectiveFrom, Amount: domain.Rupees(a.Amount)})
	}
	return rule
}
