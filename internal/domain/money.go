// Package domain holds the pure money rules. It has no I/O and no dependencies.
package domain

import (
	"math"
	"strconv"
	"strings"
)

// Rupees is a whole-rupee amount.
type Rupees int64

// MaxAmount bounds a single entry, which catches typing mistakes and keeps sums far from overflow.
const MaxAmount Rupees = 1_000_000_000

// ErrInvalidAmount is returned for text that is not a positive amount within MaxAmount.
var ErrInvalidAmount = ValidationError("amount must be a positive number up to 1,000,000,000")

// ParseRupees reads a positive decimal such as "1,249.50" and rounds any fraction up.
func ParseRupees(text string) (Rupees, error) {
	cleaned := strings.ReplaceAll(strings.TrimSpace(text), ",", "")
	whole, fraction, _ := strings.Cut(cleaned, ".")
	if !isDigits(whole) || (fraction != "" && !isDigits(fraction)) {
		return 0, ErrInvalidAmount
	}
	n, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || n == math.MaxInt64 {
		return 0, ErrInvalidAmount
	}
	if strings.Trim(fraction, "0") != "" {
		n++
	}
	amount := Rupees(n)
	if amount <= 0 || amount > MaxAmount {
		return 0, ErrInvalidAmount
	}
	return amount, nil
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
