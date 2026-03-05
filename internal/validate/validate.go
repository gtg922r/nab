// Package validate provides input-validation helpers for nab.
//
// Every value that reaches the YNAB API passes through one of these functions
// first. This is especially important when inputs originate from LLM-generated
// suggestions, which may contain plausible-looking but malformed UUIDs,
// out-of-range dates, control characters, or other invalid data.
package validate

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// uuidRe matches a canonical lowercase UUID (8-4-4-4-12 hex digits).
var uuidRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// unsafeResourceChars contains characters that must not appear in a resource
// ID path segment. These could cause URL-routing confusion or injection.
var unsafeResourceChars = regexp.MustCompile(`[?#%/\\]`)

// UUID validates that s is a well-formed, lowercase UUID.
func UUID(s string) error {
	if s == "" {
		return fmt.Errorf("UUID must not be empty")
	}
	if !uuidRe.MatchString(s) {
		return fmt.Errorf("invalid UUID %q: must match 8-4-4-4-12 lowercase hex", s)
	}
	return nil
}

// Date validates that s is a valid date in YYYY-MM-DD format.
// It rejects syntactically correct but impossible dates like 2024-02-30.
func Date(s string) error {
	if s == "" {
		return fmt.Errorf("date must not be empty")
	}
	_, err := time.Parse("2006-01-02", s)
	if err != nil {
		return fmt.Errorf("invalid date %q: expected YYYY-MM-DD", s)
	}
	return nil
}

// Amount parses a decimal string (e.g. "42.50", "-3.99") or a raw milliunit
// integer (e.g. "42500") into YNAB milliunits (1/1000 of a currency unit).
//
// Decimal inputs are multiplied by 1000 and rounded to the nearest integer.
// The result must fit in an int64 and stay within a reasonable range to
// catch hallucinated astronomical values.
func Amount(s string) (int64, error) {
	if s == "" {
		return 0, fmt.Errorf("amount must not be empty")
	}

	// If the string contains a dot it's a decimal amount.
	if strings.Contains(s, ".") {
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid amount %q: %w", s, err)
		}
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, fmt.Errorf("invalid amount %q: NaN/Inf not allowed", s)
		}
		milli := math.Round(f * 1000)
		if milli > math.MaxInt64 || milli < math.MinInt64 {
			return 0, fmt.Errorf("amount %q overflows int64 milliunits", s)
		}
		return rangeCheck(int64(milli), s)
	}

	// Otherwise treat as raw milliunits.
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount %q: %w", s, err)
	}
	return rangeCheck(v, s)
}

// maxMilliunits is a sanity cap: ~100 billion currency units.
// Anything larger is almost certainly a hallucinated value.
const maxMilliunits = 100_000_000_000_000 // 100 trillion milliunits = 100B currency units

func rangeCheck(v int64, raw string) (int64, error) {
	if v > maxMilliunits || v < -maxMilliunits {
		return 0, fmt.Errorf("amount %q (%d milliunits) exceeds sanity limit", raw, v)
	}
	return v, nil
}

// ControlChars rejects s if it contains any ASCII control character (bytes
// below 0x20) except for the common whitespace characters TAB (0x09),
// LF (0x0A), and CR (0x0D). This guards against smuggled null bytes,
// escape sequences, and other invisible characters.
func ControlChars(s string) error {
	for i, r := range s {
		if r < 0x20 && r != '\t' && r != '\n' && r != '\r' {
			return fmt.Errorf("control character U+%04X at byte offset %d", r, i)
		}
	}
	return nil
}

// ResourceID validates a string intended for use as a URL path segment
// (account ID, category ID, etc.). It rejects empty strings, control
// characters, and characters that could cause URL confusion.
func ResourceID(s string) error {
	if s == "" {
		return fmt.Errorf("resource ID must not be empty")
	}
	if err := ControlChars(s); err != nil {
		return fmt.Errorf("resource ID contains %w", err)
	}
	if unsafeResourceChars.MatchString(s) {
		return fmt.Errorf("resource ID %q contains unsafe character (?, #, %%, /, or \\)", s)
	}
	return nil
}

// Memo validates a YNAB transaction memo.
// Max length: 500 characters. Must not contain control characters.
func Memo(s string) error {
	if utf8.RuneCountInString(s) > 500 {
		return fmt.Errorf("memo too long: %d characters (max 500)", utf8.RuneCountInString(s))
	}
	if err := ControlChars(s); err != nil {
		return fmt.Errorf("memo contains %w", err)
	}
	return nil
}

// PayeeName validates a YNAB payee name.
// Max length: 200 characters. Must not contain control characters.
func PayeeName(s string) error {
	if s == "" {
		return fmt.Errorf("payee name must not be empty")
	}
	if utf8.RuneCountInString(s) > 200 {
		return fmt.Errorf("payee name too long: %d characters (max 200)", utf8.RuneCountInString(s))
	}
	if err := ControlChars(s); err != nil {
		return fmt.Errorf("payee name contains %w", err)
	}
	return nil
}
