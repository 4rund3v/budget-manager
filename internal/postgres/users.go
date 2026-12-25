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

// CreateUser adds a user together with a ledger of their own holding the given categories.
// A category's ParentID is the position of an earlier one in the list, counted from one.
func (s *Store) CreateUser(ctx context.Context, username, displayName, passwordHash string, categories []domain.Category) (userID, ledgerID int64, err error) {
	user := models.User{Username: username, DisplayName: displayName, PasswordHash: passwordHash}
	ledger := models.Ledger{Name: displayName}
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		if err := user.Insert(ctx, tx, boil.Infer()); err != nil {
			return err
		}
		if err := user.AddLedgers(ctx, tx, true, &ledger); err != nil {
			return err
		}
		ids := make([]int64, 0, len(categories))
		for _, c := range categories {
			row := models.Category{LedgerID: ledger.ID, Name: c.Name, Kind: string(c.Kind), IsSalary: c.IsSalary, IsLoan: c.IsLoan}
			if c.ParentID != 0 {
				row.ParentID = null.Int64From(ids[c.ParentID-1])
			}
			if err := row.Insert(ctx, tx, boil.Infer()); err != nil {
				return err
			}
			ids = append(ids, row.ID)
		}
		return nil
	})
	return user.ID, ledger.ID, err
}

// Credentials returns a user's ID and password hash.
func (s *Store) Credentials(ctx context.Context, username string) (userID int64, passwordHash string, err error) {
	user, err := models.Users(models.UserWhere.Username.EQ(username)).One(ctx, s.db)
	if err != nil {
		return 0, "", translate(err)
	}
	return user.ID, user.PasswordHash, nil
}

// CreateSession stores a hashed session token and clears expired sessions.
func (s *Store) CreateSession(ctx context.Context, tokenHash []byte, userID int64, expiresAt time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := models.Sessions(models.SessionWhere.ExpiresAt.LTE(time.Now())).DeleteAll(ctx, tx); err != nil {
			return err
		}
		session := models.Session{TokenHash: tokenHash, UserID: userID, ExpiresAt: expiresAt}
		return session.Insert(ctx, tx, boil.Infer())
	})
}

// SessionUser returns the user and ledger of an unexpired session.
func (s *Store) SessionUser(ctx context.Context, tokenHash []byte) (userID, ledgerID int64, err error) {
	session, err := models.Sessions(
		models.SessionWhere.TokenHash.EQ(tokenHash),
		models.SessionWhere.ExpiresAt.GT(time.Now()),
	).One(ctx, s.db)
	if err != nil {
		return 0, 0, translate(err)
	}
	user := models.User{ID: session.UserID}
	ledger, err := user.Ledgers(qm.OrderBy("id")).One(ctx, s.db)
	if err != nil {
		return 0, 0, translate(err)
	}
	return user.ID, ledger.ID, nil
}

// DeleteSession logs a session out.
func (s *Store) DeleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := models.Sessions(models.SessionWhere.TokenHash.EQ(tokenHash)).DeleteAll(ctx, s.db)
	return err
}
