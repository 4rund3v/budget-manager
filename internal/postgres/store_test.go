package postgres

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"budget-manager/internal/domain"
	"budget-manager/internal/postgres/models"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
	"github.com/jackc/pgx/v5"
)

var databaseCount atomic.Int64

type fixture struct {
	*Store
	user, ledger, bank, card, salary, food int64
}

// newFixture gives each test its own database, so tests can run in parallel.
func newFixture(t *testing.T) fixture {
	t.Helper()
	t.Parallel()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL is not set; run `make test`")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, base)
	check(t, err)
	defer func() { check(t, admin.Close(ctx)) }()
	name := fmt.Sprintf("test_%d_%d", os.Getpid(), databaseCount.Add(1))
	_, err = admin.Exec(ctx, "CREATE DATABASE "+name)
	check(t, err)

	u, err := url.Parse(base)
	check(t, err)
	u.Path = "/" + name
	f := fixture{}
	f.Store, err = Open(ctx, u.String(), 0)
	check(t, err)
	t.Cleanup(func() { check(t, f.Close()) })

	f.user, f.ledger, err = f.CreateUser(ctx, "test", "Test", "hash", nil)
	check(t, err)
	opened := date("2026-12-01")
	dueDay := int16(5)
	f.bank, err = f.CreateAccount(ctx, f.ledger, domain.Account{Name: "Bank", Type: "bank", OpeningBalance: 1000, OpenedOn: opened})
	check(t, err)
	f.card, err = f.CreateAccount(ctx, f.ledger, domain.Account{Name: "Card", Type: "credit_card", OpenedOn: opened, DueDay: &dueDay})
	check(t, err)
	f.salary, err = f.CreateCategory(ctx, f.ledger, domain.Category{Name: "Salary", Kind: domain.Income, IsSalary: true})
	check(t, err)
	f.food, err = f.CreateCategory(ctx, f.ledger, domain.Category{Name: "Food", Kind: domain.Expense})
	check(t, err)
	return f
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func date(text string) time.Time {
	d, err := time.Parse(time.DateOnly, text)
	if err != nil {
		panic(err)
	}
	return d
}

var december = domain.BudgetMonth{Year: 2026, Month: time.December}

func record(key int, e domain.Entry) domain.EntryRecord {
	return domain.EntryRecord{
		Entry: e, PaymentMethod: "upi", OccurredOn: date("2026-12-10"), BudgetMonth: december,
		ClientKey: fmt.Sprintf("00000000-0000-0000-0000-%012d", key),
	}
}

func (f fixture) add(t *testing.T, r domain.EntryRecord) int64 {
	t.Helper()
	id, err := f.CreateEntry(context.Background(), f.ledger, f.user, r)
	check(t, err)
	return id
}

// The SQL balances and reports must agree with the domain rules.
func TestBalancesAndReportsMatchDomain(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	entries := []domain.Entry{
		{Kind: domain.Income, Amount: 50000, AccountID: f.bank, CategoryID: f.salary},
		{Kind: domain.Expense, Amount: 2000, AccountID: f.card, CategoryID: f.food},
		{Kind: domain.Cashback, Amount: 100, AccountID: f.card, CategoryID: f.food},
		{Kind: domain.Cashback, Amount: 50, AccountID: f.card},
		{Kind: domain.Transfer, Amount: 1850, AccountID: f.bank, ToAccountID: f.card},
		{Kind: domain.Adjustment, Amount: -7, AccountID: f.bank},
	}
	for i, e := range entries {
		f.add(t, record(i, e))
	}

	accounts, err := f.Accounts(ctx, f.ledger)
	check(t, err)
	if len(accounts) != 2 {
		t.Fatalf("got %d accounts", len(accounts))
	}
	for _, a := range accounts {
		want := a.OpeningBalance
		for _, e := range entries {
			want += e.BalanceEffect(a.ID)
		}
		if a.Balance != want {
			t.Errorf("%s balance = %d; want %d", a.Name, a.Balance, want)
		}
	}

	trend, err := f.Trend(ctx, f.ledger, domain.BudgetMonth{Year: 2026, Month: time.November}, december)
	check(t, err)
	if len(trend) != 2 || trend[0].Totals != (domain.Totals{}) || trend[1].Totals != domain.Summarize(entries) {
		t.Errorf("trend = %+v", trend)
	}

	spending, err := f.SpendingByCategory(ctx, f.ledger, december)
	check(t, err)
	if len(spending) != 2 || spending[0].Name != "Food" || spending[0].Amount != 1900 || spending[1].Amount != -50 {
		t.Errorf("spending = %+v", spending)
	}
}

func TestRetriedEntryIsStoredOnce(t *testing.T) {
	f := newFixture(t)
	r := record(1, domain.Entry{Kind: domain.Expense, Amount: 10, AccountID: f.bank, CategoryID: f.food})
	if first, second := f.add(t, r), f.add(t, r); first != second {
		t.Errorf("got IDs %d and %d", first, second)
	}
	got, err := f.Entries(context.Background(), f.ledger, domain.EntryFilter{From: december, To: december, CategoryID: f.food})
	check(t, err)
	if len(got) != 1 || got[0].Entry != r.Entry || got[0].BudgetMonth != december {
		t.Errorf("entries = %+v", got)
	}
}

func TestUpdateAndDeleteAreAudited(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	r := record(1, domain.Entry{Kind: domain.Expense, Amount: 10, AccountID: f.bank, CategoryID: f.food})
	r.ID = f.add(t, r)
	r.Amount = 25
	check(t, f.UpdateEntry(ctx, f.ledger, f.user, r))
	check(t, f.DeleteEntry(ctx, f.ledger, f.user, r.ID))

	rows, err := models.AuditLogs(qm.OrderBy("id")).All(ctx, f.db)
	check(t, err)
	var log []string
	for _, r := range rows {
		line := r.Action
		for _, version := range []null.JSON{r.Before, r.After} {
			if version.Valid {
				var e models.Entry
				check(t, version.Unmarshal(&e))
				line += fmt.Sprintf(" %d", e.Amount)
			}
		}
		log = append(log, line)
	}
	if got, want := fmt.Sprint(log), "[create 10 update 10 25 delete 25]"; got != want {
		t.Errorf("audit log = %s; want %s", got, want)
	}
}

func TestLedgersAreIsolated(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	otherUser, otherLedger, err := f.CreateUser(ctx, "other", "Other", "hash", nil)
	check(t, err)
	r := record(1, domain.Entry{Kind: domain.Expense, Amount: 10, AccountID: f.bank, CategoryID: f.food})
	r.ID = f.add(t, r)

	if err := f.UpdateEntry(ctx, otherLedger, otherUser, r); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("update from another ledger: %v", err)
	}
	if err := f.DeleteEntry(ctx, otherLedger, otherUser, r.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("delete from another ledger: %v", err)
	}
	if _, err := f.CreateEntry(ctx, otherLedger, otherUser, r); !errors.Is(err, domain.ErrInvalidReference) {
		t.Errorf("use of another ledger's account: %v", err)
	}
}

func TestSessions(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	check(t, f.CreateSession(ctx, []byte("live"), f.user, time.Now().Add(time.Hour)))
	check(t, f.CreateSession(ctx, []byte("expired"), f.user, time.Now().Add(-time.Hour)))

	user, ledger, err := f.SessionUser(ctx, []byte("live"))
	check(t, err)
	if user != f.user || ledger != f.ledger {
		t.Errorf("session belongs to user %d, ledger %d", user, ledger)
	}
	if _, _, err := f.SessionUser(ctx, []byte("expired")); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expired session: %v", err)
	}
	check(t, f.DeleteSession(ctx, []byte("live")))
	if _, _, err := f.SessionUser(ctx, []byte("live")); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("logged-out session: %v", err)
	}
	if _, _, err := f.CreateUser(ctx, "test", "Again", "hash", nil); !errors.Is(err, domain.ErrDuplicate) {
		t.Errorf("duplicate username: %v", err)
	}
}

// Past entries fill in reports, but the opening balance already includes them.
func TestEntriesBeforeOpeningDoNotChangeBalance(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	for i, day := range []string{"2026-11-30", "2026-12-01"} {
		r := record(i, domain.Entry{Kind: domain.Income, Amount: 500, AccountID: f.bank, CategoryID: f.salary})
		r.OccurredOn = date(day)
		f.add(t, r)
	}
	accounts, err := f.Accounts(ctx, f.ledger)
	check(t, err)
	for _, a := range accounts {
		if a.ID == f.bank && a.Balance != 1500 {
			t.Errorf("balance = %d; want 1500", a.Balance)
		}
	}
}

func TestOpenWaitsForTheDatabase(t *testing.T) {
	t.Parallel()
	const unused = "postgres://nobody@127.0.0.1:1/none?sslmode=disable"
	start := time.Now()
	if _, err := Open(context.Background(), unused, 1500*time.Millisecond); err == nil {
		t.Fatal("connected to nothing")
	}
	if waited := time.Since(start); waited < 1500*time.Millisecond {
		t.Errorf("gave up after %s", waited)
	}
}
