package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"regexp"
	"sync"
	"time"

	"budget-manager/internal/domain"

	"golang.org/x/crypto/bcrypt"
)

// Login errors. Wrong usernames and wrong passwords look the same on purpose.
var (
	ErrBadLogin        = errors.New("username or password is wrong")
	ErrTooManyAttempts = errors.New("too many failed logins; try again in 15 minutes")
	ErrWeakPassword    = domain.ValidationError("password must be 10 to 72 bytes long")
	ErrUsername        = domain.ValidationError("username must be 2 to 32 lowercase letters, digits, dots, dashes or underscores")
)

const (
	// PasswordCost is the bcrypt cost for production. Tests use a cheaper one.
	PasswordCost = 12
	// SessionLifetime is how long a login lasts.
	SessionLifetime = 30 * 24 * time.Hour

	maxFailures   = 5
	failureWindow = 15 * time.Minute
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9_.-]{2,32}$`)

// AuthStore is the storage that Auth needs.
type AuthStore interface {
	CreateUser(ctx context.Context, username, displayName, passwordHash string, categories []domain.Category) (userID, ledgerID int64, err error)
	Credentials(ctx context.Context, username string) (userID int64, passwordHash string, err error)
	CreateSession(ctx context.Context, tokenHash []byte, userID int64, expiresAt time.Time) error
	SessionUser(ctx context.Context, tokenHash []byte) (userID, ledgerID int64, err error)
	DeleteSession(ctx context.Context, tokenHash []byte) error
}

// Auth manages users and sessions.
type Auth struct {
	store        AuthStore
	passwordCost int
	now          func() time.Time
	dummyHash    []byte

	mu       sync.Mutex
	failures map[string][]time.Time
}

// NewAuth returns an Auth backed by store that hashes passwords with the given bcrypt cost.
func NewAuth(store AuthStore, passwordCost int) (*Auth, error) {
	// Checked when a username is unknown, so response time does not reveal which names exist.
	dummy, err := bcrypt.GenerateFromPassword([]byte(rand.Text()), passwordCost)
	if err != nil {
		return nil, err
	}
	return &Auth{store: store, now: time.Now, passwordCost: passwordCost, dummyHash: dummy, failures: map[string][]time.Time{}}, nil
}

// Register creates a user with their own ledger and the default categories.
func (a *Auth) Register(ctx context.Context, username, displayName, password string) error {
	if !usernamePattern.MatchString(username) {
		return ErrUsername
	}
	if len(password) < 10 || len(password) > 72 {
		return ErrWeakPassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), a.passwordCost)
	if err != nil {
		return err
	}
	_, _, err = a.store.CreateUser(ctx, username, displayName, string(hash), defaultCategories())
	return err
}

// Login checks a password and returns a new session token.
func (a *Auth) Login(ctx context.Context, username, password string) (string, error) {
	if !usernamePattern.MatchString(username) {
		return "", ErrBadLogin
	}
	// Counted before the slow password check, so parallel guesses cannot slip past the limit.
	if !a.reserveAttempt(username) {
		return "", ErrTooManyAttempts
	}
	userID, hash, err := a.store.Credentials(ctx, username)
	known := err == nil
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return "", err
	}
	if !known {
		hash = string(a.dummyHash)
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil || !known {
		return "", ErrBadLogin
	}
	a.clearAttempts(username)
	token := rand.Text()
	return token, a.store.CreateSession(ctx, hashToken(token), userID, a.now().Add(SessionLifetime))
}

// Authenticate returns the session for a token.
func (a *Auth) Authenticate(ctx context.Context, token string) (Session, error) {
	userID, ledgerID, err := a.store.SessionUser(ctx, hashToken(token))
	return Session{userID, ledgerID}, err
}

// Logout ends a session.
func (a *Auth) Logout(ctx context.Context, token string) error {
	return a.store.DeleteSession(ctx, hashToken(token))
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func (a *Auth) reserveAttempt(username string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	// Dropping stale names keeps the map small when many usernames are tried.
	for name, times := range a.failures {
		if now.Sub(times[len(times)-1]) > failureWindow {
			delete(a.failures, name)
		}
	}
	if len(a.failures[username]) >= maxFailures {
		return false
	}
	a.failures[username] = append(a.failures[username], now)
	return true
}

func (a *Auth) clearAttempts(username string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.failures, username)
}

// defaultCategories lists what a new ledger starts with. A ParentID here is the position of
// an earlier category, counted from one.
func defaultCategories() []domain.Category {
	categories := []domain.Category{{Name: "Salary", Kind: domain.Income, IsSalary: true}}
	for _, name := range []string{"Borrowed", "Loan returned to me"} {
		categories = append(categories, domain.Category{Name: name, Kind: domain.Income, IsLoan: true})
	}
	for _, name := range []string{"Lent", "Loan I repaid"} {
		categories = append(categories, domain.Category{Name: name, Kind: domain.Expense, IsLoan: true})
	}
	categories = append(categories, domain.Category{Name: "Other income", Kind: domain.Income})
	for _, name := range []string{
		"Bike", "Car", "Clothes", "Electricity", "Food", "Food outside", "Groceries", "Health insurance", "Internet", "Loan repayment",
		"Medical", "Online shopping", "Phone", "Public transport", "Rent",
		"Term insurance", "Travel", "Untracked", "Water",
	} {
		c := domain.Category{Name: name, Kind: domain.Expense}
		if name == "Food outside" {
			c.ParentID = int64(len(categories)) // Food, just before it
		}
		categories = append(categories, c)
	}
	return categories
}
