package output

import (
	"math"
	"testing"
)

func TestFormatAmount(t *testing.T) {
	tests := []struct {
		name       string
		milliunits int64
		symbol     string
		want       string
	}{
		{"zero", 0, "$", "$0.00"},
		{"positive whole", 5000, "$", "$5.00"},
		{"positive fractional", 123930, "$", "$123.93"},
		{"negative", -50000, "$", "-$50.00"},
		{"negative fractional", -1230, "$", "-$1.23"},
		{"large amount", 1234567890, "$", "$1234567.89"},
		{"empty symbol defaults to $", 1000, "", "$1.00"},
		{"euro symbol", 2500, "€", "€2.50"},
		{"rounding up", 1005, "$", "$1.01"},
		{"rounding boundary", 999, "$", "$1.00"},
		{"small amount", 10, "$", "$0.01"},
		{"one milliunit", 1, "$", "$0.00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatAmount(tt.milliunits, tt.symbol)
			if got != tt.want {
				t.Errorf("FormatAmount(%d, %q) = %q, want %q", tt.milliunits, tt.symbol, got, tt.want)
			}
		})
	}
}

func TestParseAmount(t *testing.T) {
	tests := []struct {
		name    string
		s       string
		want    int64
		wantErr bool
	}{
		// Core: always interprets as human currency
		{"whole dollar", "50", 50000, false},
		{"whole dollar negative", "-50", -50000, false},
		{"decimal", "50.00", 50000, false},
		{"decimal negative", "-50.00", -50000, false},
		{"decimal cents", "50.12", 50120, false},
		{"with dollar sign", "$50.00", 50000, false},
		{"negative with dollar", "-$50.00", -50000, false},
		{"dollar no decimal", "$25", 25000, false},

		// The critical case: "50" must mean $50, not 50 milliunits
		{"integer is dollars not milliunits", "100", 100000, false},
		{"large integer is dollars", "1000", 1000000, false},

		// Fractional (sub-cent)
		{"fractional cents", "1.234", 1234, false},

		// Zero
		{"zero", "0", 0, false},
		{"zero decimal", "0.00", 0, false},

		// Currency symbols
		{"euro symbol", "€100.50", 100500, false},
		{"pound symbol", "£50", 50000, false},

		// Errors
		{"empty string", "", 0, true},
		{"invalid", "abc", 0, true},
		{"only symbol", "$", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseAmount(tt.s)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseAmount(%q) error = %v, wantErr %v", tt.s, err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("ParseAmount(%q) = %d, want %d", tt.s, got, tt.want)
			}
		})
	}
}

func TestMilliunitsToDecimal(t *testing.T) {
	tests := []struct {
		name       string
		milliunits int64
		want       float64
	}{
		{"zero", 0, 0.0},
		{"positive", 50000, 50.0},
		{"negative", -50000, -50.0},
		{"fractional", 1234, 1.234},
		{"large", 1234567890, 1234567.89},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MilliunitsToDecimal(tt.milliunits)
			if math.Abs(got-tt.want) > 0.001 {
				t.Errorf("MilliunitsToDecimal(%d) = %f, want %f", tt.milliunits, got, tt.want)
			}
		})
	}
}
