package output

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// FormatAmount converts milliunits to display string.
// e.g., 123930 -> "$123.93", -50000 -> "-$50.00"
func FormatAmount(milliunits int64, symbol string) string {
	if symbol == "" {
		symbol = "$"
	}
	neg := milliunits < 0
	abs := milliunits
	if neg {
		abs = -abs
	}
	whole := abs / 1000
	frac := abs % 1000
	// Round fractional milliunits to cents (2 decimal places).
	// 1000 milliunits = 1.000 currency units, so we convert to cents by
	// dividing by 10 and rounding.
	cents := (frac + 5) / 10 // round half-up
	if cents >= 100 {
		whole++
		cents -= 100
	}
	if neg {
		return fmt.Sprintf("-%s%d.%02d", symbol, whole, cents)
	}
	return fmt.Sprintf("%s%d.%02d", symbol, whole, cents)
}

// ParseAmount parses a human amount string to milliunits.
// Accepts: "50.00", "-50.00", "$50.00", "-$50.00", "50000" (milliunits with flag).
func ParseAmount(s string, isMilliunits bool) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty amount string")
	}

	if isMilliunits {
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid milliunit amount %q: %w", s, err)
		}
		return v, nil
	}

	// Strip currency symbols.
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	}
	// Remove common currency symbols.
	s = strings.TrimLeft(s, "$€£¥")
	s = strings.TrimSpace(s)

	if s == "" {
		return 0, fmt.Errorf("no numeric value found")
	}

	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount %q: %w", s, err)
	}

	milliunits := int64(math.Round(f * 1000))
	if neg {
		milliunits = -milliunits
	}
	return milliunits, nil
}

// MilliunitsToDecimal converts milliunits to float for display.
func MilliunitsToDecimal(milliunits int64) float64 {
	return float64(milliunits) / 1000.0
}
