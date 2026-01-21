package fakturaxl

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

// Amount represents a monetary amount in the smallest currency unit (grosze/cents).
// For example, 9990 represents 99.90 PLN.
// This avoids floating-point precision issues common in financial calculations.
type Amount int64

// Grosze creates an Amount from grosze (1/100 of PLN).
// For example, Grosze(9990) represents 99.90 PLN.
func Grosze(g int64) Amount {
	return Amount(g)
}

// Cents is an alias for Grosze for familiarity with other currencies.
func Cents(c int64) Amount {
	return Amount(c)
}

// AmountFromFloat creates an Amount from a float64, rounding to 2 decimal places.
// Use with caution due to floating-point representation issues.
// Prefer Grosze for precise values.
func AmountFromFloat(f float64) Amount {
	if f < 0 {
		return Amount(int64(f*100 - 0.5))
	}
	return Amount(int64(f*100 + 0.5))
}

// ParseAmount parses a string in "X.XX" format into an Amount.
// Returns an error if the format is invalid.
func ParseAmount(s string) (Amount, error) {
	if s == "" {
		return 0, nil
	}

	negative := false
	if strings.HasPrefix(s, "-") {
		negative = true
		s = s[1:]
	}

	parts := strings.Split(s, ".")
	if len(parts) != 2 || len(parts[1]) != 2 {
		return 0, fmt.Errorf("invalid amount format %q: must be in X.XX format", s)
	}

	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount format %q: %w", s, err)
	}

	frac, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount format %q: %w", s, err)
	}

	result := whole*100 + frac
	if negative {
		result = -result
	}
	return Amount(result), nil
}

// Int64 returns the amount as an int64 in the smallest currency unit.
func (a Amount) Int64() int64 {
	return int64(a)
}

// IsZero returns true if the amount is zero.
func (a Amount) IsZero() bool {
	return a == 0
}

// String returns the string representation in "X.XX" format.
func (a Amount) String() string {
	negative := a < 0
	if negative {
		a = -a
	}
	whole := a / 100
	frac := a % 100
	if negative {
		return fmt.Sprintf("-%d.%02d", whole, frac)
	}
	return fmt.Sprintf("%d.%02d", whole, frac)
}

// MarshalXML implements xml.Marshaler.
func (a Amount) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	return e.EncodeElement(a.String(), start)
}

// UnmarshalXML implements xml.Unmarshaler.
func (a *Amount) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var s string
	if err := d.DecodeElement(&s, &start); err != nil {
		return err
	}
	parsed, err := ParseAmount(s)
	if err != nil {
		return err
	}
	*a = parsed
	return nil
}

// Quantity represents a quantity value in thousandths (millis).
// For example, 1500 represents 1.500 units.
// The API uses 3 decimal places for quantities.
type Quantity int64

// Millis creates a Quantity from thousandths.
// For example, Millis(1500) represents 1.500 units.
func Millis(m int64) Quantity {
	return Quantity(m)
}

// QuantityFromInt creates a Quantity from a whole number.
// For example, QuantityFromInt(5) represents 5.000 units.
func QuantityFromInt(n int) Quantity {
	return Quantity(n * 1000)
}

// QuantityFromFloat creates a Quantity from a float64.
func QuantityFromFloat(f float64) Quantity {
	if f < 0 {
		return Quantity(int64(f*1000 - 0.5))
	}
	return Quantity(int64(f*1000 + 0.5))
}

// ParseQuantity parses a string in "X.XXX" format into a Quantity.
func ParseQuantity(s string) (Quantity, error) {
	if s == "" {
		return 0, nil
	}

	negative := false
	if strings.HasPrefix(s, "-") {
		negative = true
		s = s[1:]
	}

	parts := strings.Split(s, ".")
	if len(parts) != 2 || len(parts[1]) != 3 {
		return 0, fmt.Errorf("invalid quantity format %q: must be in X.XXX format", s)
	}

	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid quantity format %q: %w", s, err)
	}

	frac, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid quantity format %q: %w", s, err)
	}

	result := whole*1000 + frac
	if negative {
		result = -result
	}
	return Quantity(result), nil
}

// Int64 returns the quantity as an int64 in thousandths.
func (q Quantity) Int64() int64 {
	return int64(q)
}

// String returns the string representation in "X.XXX" format.
func (q Quantity) String() string {
	negative := q < 0
	if negative {
		q = -q
	}
	whole := q / 1000
	frac := q % 1000
	if negative {
		return fmt.Sprintf("-%d.%03d", whole, frac)
	}
	return fmt.Sprintf("%d.%03d", whole, frac)
}

// MarshalXML implements xml.Marshaler.
func (q Quantity) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	return e.EncodeElement(q.String(), start)
}

// UnmarshalXML implements xml.Unmarshaler.
func (q *Quantity) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var s string
	if err := d.DecodeElement(&s, &start); err != nil {
		return err
	}
	parsed, err := ParseQuantity(s)
	if err != nil {
		return err
	}
	*q = parsed
	return nil
}
