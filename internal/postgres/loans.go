package postgres

import (
	"context"
	"database/sql"

	"budget-manager/internal/domain"
	"budget-manager/internal/postgres/models"

	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
)

// CreateLoan adds a loan with the money borrowed so far and returns its ID.
func (s *Store) CreateLoan(ctx context.Context, ledgerID int64, l domain.Loan) (int64, error) {
	row := models.Loan{
		LedgerID: ledgerID, Name: l.Name, Lender: l.Lender, Rate: l.Rate, Payment: int64(l.Payment),
		EveryMonths: int16(l.EveryMonths), FirstPaymentOn: l.FirstPaymentOn, //nolint:gosec // validated as 1 to 12
	}
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		if err := row.Insert(ctx, tx, boil.Infer()); err != nil {
			return err
		}
		for _, d := range l.Disbursements {
			stage := models.LoanDisbursement{LedgerID: ledgerID, LoanID: row.ID, PaidOn: d.On, Amount: int64(d.Amount)}
			if err := stage.Insert(ctx, tx, boil.Infer()); err != nil {
				return err
			}
		}
		return nil
	})
	return row.ID, err
}

// UpdateLoan changes a loan's terms.
func (s *Store) UpdateLoan(ctx context.Context, ledgerID int64, l domain.Loan) error {
	c := models.LoanColumns
	changed, err := models.Loans(
		models.LoanWhere.LedgerID.EQ(ledgerID), models.LoanWhere.ID.EQ(l.ID),
	).UpdateAll(ctx, s.db, models.M{
		c.Name: l.Name, c.Lender: l.Lender, c.Rate: l.Rate, c.Payment: int64(l.Payment),
		c.EveryMonths: l.EveryMonths, c.FirstPaymentOn: l.FirstPaymentOn,
	})
	return requireChange(changed, err)
}

// SetDisbursement records money borrowed on a day, replacing that day's amount.
func (s *Store) SetDisbursement(ctx context.Context, ledgerID, loanID int64, d domain.DatedAmount) error {
	row := models.LoanDisbursement{LedgerID: ledgerID, LoanID: loanID, PaidOn: d.On, Amount: int64(d.Amount)}
	c := models.LoanDisbursementColumns
	return translate(row.Upsert(ctx, s.db, true, []string{c.LedgerID, c.LoanID, c.PaidOn}, boil.Whitelist(c.Amount), boil.Infer()))
}

// Loans lists loans with the money borrowed.
func (s *Store) Loans(ctx context.Context, ledgerID int64) ([]domain.Loan, error) {
	rows, err := models.Loans(models.LoanWhere.LedgerID.EQ(ledgerID), qm.OrderBy("name")).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	stages, err := models.LoanDisbursements(
		models.LoanDisbursementWhere.LedgerID.EQ(ledgerID), qm.OrderBy("paid_on"),
	).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	borrowed := map[int64][]domain.DatedAmount{}
	for _, d := range stages {
		borrowed[d.LoanID] = append(borrowed[d.LoanID], domain.DatedAmount{On: d.PaidOn, Amount: domain.Rupees(d.Amount)})
	}
	loans := make([]domain.Loan, len(rows))
	for i, r := range rows {
		loans[i] = domain.Loan{
			ID: r.ID, Name: r.Name, Lender: r.Lender, Rate: r.Rate, Payment: domain.Rupees(r.Payment),
			EveryMonths: int(r.EveryMonths), FirstPaymentOn: r.FirstPaymentOn, Disbursements: borrowed[r.ID],
		}
	}
	return loans, nil
}

// LoanPayments lists entries that repaid loans.
func (s *Store) LoanPayments(ctx context.Context, ledgerID int64) ([]domain.EntryRecord, error) {
	return s.entries(ctx, models.EntryWhere.LedgerID.EQ(ledgerID), models.EntryWhere.LoanID.IsNotNull())
}
