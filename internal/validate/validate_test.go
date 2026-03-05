package validate

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// UUID
// ---------------------------------------------------------------------------

func TestUUID_Valid(t *testing.T) {
	valid := []string{
		"550e8400-e29b-41d4-a716-446655440000",
		"00000000-0000-0000-0000-000000000000",
		"ffffffff-ffff-ffff-ffff-ffffffffffff",
	}
	for _, id := range valid {
		assert.NoError(t, UUID(id), "should accept %q", id)
	}
}

func TestUUID_Invalid(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"too short", "550e8400-e29b-41d4-a716"},
		{"uppercase", "550E8400-E29B-41D4-A716-446655440000"},
		{"no dashes", "550e8400e29b41d4a716446655440000"},
		{"wrong dash positions", "550e840-0e29b-41d4-a716-446655440000"},
		{"contains g", "550e8400-e29b-41d4-a716-44665544000g"},
		{"spaces", "550e8400-e29b-41d4-a716-44665544000 "},
		{"hallucinated - extra group", "550e8400-e29b-41d4-a716-446655440000-abcd"},
		{"hallucinated - short segment", "550e840-e29b-41d4-a716-446655440000"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Error(t, UUID(tc.input))
		})
	}
}

// ---------------------------------------------------------------------------
// Date
// ---------------------------------------------------------------------------

func TestDate_Valid(t *testing.T) {
	valid := []string{"2024-01-01", "2024-12-31", "2000-02-29", "1999-06-15"}
	for _, d := range valid {
		assert.NoError(t, Date(d), "should accept %q", d)
	}
}

func TestDate_Invalid(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"wrong format - US", "01/15/2024"},
		{"wrong format - EU", "15-01-2024"},
		{"wrong separator", "2024/01/15"},
		{"impossible day", "2024-02-30"},
		{"impossible month", "2024-13-01"},
		{"non-leap year", "2023-02-29"},
		{"day zero", "2024-01-00"},
		{"month zero", "2024-00-15"},
		{"hallucinated - extra precision", "2024-01-15T00:00:00Z"},
		{"hallucinated - words", "January 15, 2024"},
		{"hallucinated - partial", "2024-1-5"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Error(t, Date(tc.input))
		})
	}
}

// ---------------------------------------------------------------------------
// Amount
// ---------------------------------------------------------------------------

func TestAmount_Decimal(t *testing.T) {
	cases := []struct {
		input string
		want  int64
	}{
		{"42.50", 42500},
		{"-3.99", -3990},
		{"0.00", 0},
		{"0.001", 1},     // sub-milliunit rounds
		{"0.0005", 1},    // rounds up
		{"0.0004", 0},    // rounds down
		{"100.123", 100123},
		{"-100.999", -100999},
		{"1.0", 1000},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			got, err := Amount(tc.input)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAmount_Milliunits(t *testing.T) {
	cases := []struct {
		input string
		want  int64
	}{
		{"42500", 42500},
		{"-3990", -3990},
		{"0", 0},
		{"-1", -1},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			got, err := Amount(tc.input)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAmount_Invalid(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"letters", "abc"},
		{"hallucinated - currency symbol", "$42.50"},
		{"hallucinated - commas", "1,234.56"},
		{"hallucinated - multiple dots", "1.234.56"},
		{"hallucinated - spaces", "42 50"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Amount(tc.input)
			assert.Error(t, err)
		})
	}
}

func TestAmount_SanityLimit(t *testing.T) {
	// Just within range.
	_, err := Amount("99999999999.999")
	assert.NoError(t, err)

	// Beyond range.
	_, err = Amount("999999999999999")
	assert.Error(t, err, "should reject astronomical milliunit value")
}

// ---------------------------------------------------------------------------
// ControlChars
// ---------------------------------------------------------------------------

func TestControlChars_Valid(t *testing.T) {
	valid := []string{
		"hello world",
		"line\nbreak",
		"tab\there",
		"cr\rhere",
		"emoji 🎉",
		"", // empty is fine
	}
	for _, s := range valid {
		assert.NoError(t, ControlChars(s))
	}
}

func TestControlChars_Invalid(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"null byte", "hello\x00world"},
		{"bell", "ring\x07ring"},
		{"backspace", "back\x08space"},
		{"escape", "esc\x1bseq"},
		{"form feed", "page\x0cbreak"},
		{"unit separator", "field\x1fsep"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ControlChars(tc.input)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "control character")
		})
	}
}

// ---------------------------------------------------------------------------
// ResourceID
// ---------------------------------------------------------------------------

func TestResourceID_Valid(t *testing.T) {
	valid := []string{
		"550e8400-e29b-41d4-a716-446655440000",
		"last-used",
		"my-account",
	}
	for _, id := range valid {
		assert.NoError(t, ResourceID(id), "should accept %q", id)
	}
}

func TestResourceID_Invalid(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"question mark", "id?query=1"},
		{"hash", "id#fragment"},
		{"percent", "id%20encoded"},
		{"forward slash", "path/segment"},
		{"backslash", "path\\segment"},
		{"null byte", "id\x00evil"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Error(t, ResourceID(tc.input))
		})
	}
}

// ---------------------------------------------------------------------------
// Memo
// ---------------------------------------------------------------------------

func TestMemo_Valid(t *testing.T) {
	assert.NoError(t, Memo(""))                              // empty memo is fine
	assert.NoError(t, Memo("Groceries at Trader Joe's"))     // normal
	assert.NoError(t, Memo(strings.Repeat("x", 500)))        // exactly at limit
	assert.NoError(t, Memo("multi\nline\nmemo"))              // newlines OK
}

func TestMemo_Invalid(t *testing.T) {
	// Too long.
	err := Memo(strings.Repeat("x", 501))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "too long")

	// Control character.
	err = Memo("null\x00byte")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "control character")
}

func TestMemo_Unicode(t *testing.T) {
	// 500 multi-byte runes should be OK (rune count, not byte count).
	assert.NoError(t, Memo(strings.Repeat("é", 500)))
	assert.Error(t, Memo(strings.Repeat("é", 501)))
}

// ---------------------------------------------------------------------------
// PayeeName
// ---------------------------------------------------------------------------

func TestPayeeName_Valid(t *testing.T) {
	assert.NoError(t, PayeeName("Trader Joe's"))
	assert.NoError(t, PayeeName(strings.Repeat("a", 200)))
}

func TestPayeeName_Invalid(t *testing.T) {
	cases := []struct {
		name  string
		input string
		msg   string
	}{
		{"empty", "", "must not be empty"},
		{"too long", strings.Repeat("a", 201), "too long"},
		{"control char", "payee\x00name", "control character"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := PayeeName(tc.input)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tc.msg)
		})
	}
}

// ---------------------------------------------------------------------------
// Hallucination-specific tests
// ---------------------------------------------------------------------------

func TestHallucination_UUIDLooksAlmostRight(t *testing.T) {
	// LLMs sometimes generate UUIDs with wrong lengths or mixed case.
	bogus := []string{
		"550e8400-e29b-41d4-a716-4466554400",       // last segment too short
		"550e8400-e29b-41d4-a716-44665544000000",     // last segment too long
		"550E8400-e29b-41d4-a716-446655440000",       // mixed case
		"550e8400-e29b-41d4-a716_446655440000",       // underscore instead of dash
		"{550e8400-e29b-41d4-a716-446655440000}",     // braces
	}
	for _, id := range bogus {
		assert.Error(t, UUID(id), "should reject %q", id)
	}
}

func TestHallucination_DateLooksAlmostRight(t *testing.T) {
	// LLMs sometimes output dates in nearly-correct formats.
	bogus := []string{
		"2024-1-15",     // single-digit month
		"2024-01-5",     // single-digit day
		"24-01-15",      // two-digit year
		"2024-01-15 ",   // trailing space
		" 2024-01-15",   // leading space
	}
	for _, d := range bogus {
		assert.Error(t, Date(d), "should reject %q", d)
	}
}

func TestHallucination_AmountWithCurrencySymbol(t *testing.T) {
	symbols := []string{"$100.00", "€50.00", "£25.00", "¥1000", "-$42.50"}
	for _, s := range symbols {
		_, err := Amount(s)
		assert.Error(t, err, "should reject %q", s)
	}
}
