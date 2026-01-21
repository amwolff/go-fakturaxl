package fakturaxl_test

import (
	"encoding/xml"
	"testing"

	"github.com/zeebo/assert"

	"github.com/amwolff/go-fakturaxl"
)

func TestGrosze(t *testing.T) {
	a := fakturaxl.Grosze(9990)
	assert.Equal(t, int64(9990), a.Int64())
	assert.Equal(t, "99.90", a.String())
}

func TestCents(t *testing.T) {
	a := fakturaxl.Cents(1234)
	assert.Equal(t, int64(1234), a.Int64())
	assert.Equal(t, "12.34", a.String())
}

func TestAmountFromFloat(t *testing.T) {
	tests := []struct {
		input    float64
		expected int64
	}{
		{99.90, 9990},
		{0.01, 1},
		{0.00, 0},
		{-99.90, -9990},
		{123.456, 12346}, // rounds
	}

	for _, tt := range tests {
		a := fakturaxl.AmountFromFloat(tt.input)
		assert.Equal(t, tt.expected, a.Int64())
	}
}

func TestParseAmount(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
		hasError bool
	}{
		{"99.90", 9990, false},
		{"0.01", 1, false},
		{"0.00", 0, false},
		{"-99.90", -9990, false},
		{"1234.56", 123456, false},
		{"", 0, false},
		{"99", 0, true},     // missing decimal
		{"99.9", 0, true},   // only 1 decimal place
		{"99.900", 0, true}, // 3 decimal places
		{"abc.00", 0, true}, // invalid number
		{"99.ab", 0, true},  // invalid fraction
	}

	for _, tt := range tests {
		a, err := fakturaxl.ParseAmount(tt.input)
		if tt.hasError {
			assert.Error(t, err)
		} else {
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, a.Int64())
		}
	}
}

func TestAmountString(t *testing.T) {
	tests := []struct {
		grosze   int64
		expected string
	}{
		{9990, "99.90"},
		{1, "0.01"},
		{0, "0.00"},
		{-9990, "-99.90"},
		{-1, "-0.01"},
		{100, "1.00"},
		{12345678, "123456.78"},
	}

	for _, tt := range tests {
		a := fakturaxl.Grosze(tt.grosze)
		assert.Equal(t, tt.expected, a.String())
	}
}

func TestAmountIsZero(t *testing.T) {
	assert.True(t, fakturaxl.Grosze(0).IsZero())
	assert.False(t, fakturaxl.Grosze(1).IsZero())
	assert.False(t, fakturaxl.Grosze(-1).IsZero())
}

func TestAmountXMLMarshal(t *testing.T) {
	type wrapper struct {
		XMLName xml.Name         `xml:"test"`
		Amount  fakturaxl.Amount `xml:"amount"`
	}

	w := wrapper{Amount: fakturaxl.Grosze(9990)}
	data, err := xml.Marshal(w)
	assert.NoError(t, err)
	assert.Equal(t, "<test><amount>99.90</amount></test>", string(data))
}

func TestAmountXMLUnmarshal(t *testing.T) {
	type wrapper struct {
		XMLName xml.Name         `xml:"test"`
		Amount  fakturaxl.Amount `xml:"amount"`
	}

	var w wrapper
	err := xml.Unmarshal([]byte("<test><amount>99.90</amount></test>"), &w)
	assert.NoError(t, err)
	assert.Equal(t, int64(9990), w.Amount.Int64())
}

func TestQuantityFromInt(t *testing.T) {
	q := fakturaxl.QuantityFromInt(5)
	assert.Equal(t, int64(5000), q.Int64())
	assert.Equal(t, "5.000", q.String())
}

func TestMillis(t *testing.T) {
	q := fakturaxl.Millis(1500)
	assert.Equal(t, int64(1500), q.Int64())
	assert.Equal(t, "1.500", q.String())
}

func TestQuantityFromFloat(t *testing.T) {
	tests := []struct {
		input    float64
		expected int64
	}{
		{1.5, 1500},
		{0.001, 1},
		{0.0, 0},
		{-1.5, -1500},
		{1.2345, 1235}, // rounds
	}

	for _, tt := range tests {
		q := fakturaxl.QuantityFromFloat(tt.input)
		assert.Equal(t, tt.expected, q.Int64())
	}
}

func TestParseQuantity(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
		hasError bool
	}{
		{"1.500", 1500, false},
		{"0.001", 1, false},
		{"0.000", 0, false},
		{"-1.500", -1500, false},
		{"123.456", 123456, false},
		{"", 0, false},
		{"1", 0, true},       // missing decimal
		{"1.5", 0, true},     // only 1 decimal place
		{"1.50", 0, true},    // only 2 decimal places
		{"abc.000", 0, true}, // invalid number
		{"1.abc", 0, true},   // invalid fraction
	}

	for _, tt := range tests {
		q, err := fakturaxl.ParseQuantity(tt.input)
		if tt.hasError {
			assert.Error(t, err)
		} else {
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, q.Int64())
		}
	}
}

func TestQuantityString(t *testing.T) {
	tests := []struct {
		millis   int64
		expected string
	}{
		{1500, "1.500"},
		{1, "0.001"},
		{0, "0.000"},
		{-1500, "-1.500"},
		{-1, "-0.001"},
		{1000, "1.000"},
		{12345678, "12345.678"},
	}

	for _, tt := range tests {
		q := fakturaxl.Millis(tt.millis)
		assert.Equal(t, tt.expected, q.String())
	}
}

func TestQuantityXMLMarshal(t *testing.T) {
	type wrapper struct {
		XMLName  xml.Name           `xml:"test"`
		Quantity fakturaxl.Quantity `xml:"quantity"`
	}

	w := wrapper{Quantity: fakturaxl.QuantityFromInt(5)}
	data, err := xml.Marshal(w)
	assert.NoError(t, err)
	assert.Equal(t, "<test><quantity>5.000</quantity></test>", string(data))
}

func TestQuantityXMLUnmarshal(t *testing.T) {
	type wrapper struct {
		XMLName  xml.Name           `xml:"test"`
		Quantity fakturaxl.Quantity `xml:"quantity"`
	}

	var w wrapper
	err := xml.Unmarshal([]byte("<test><quantity>1.500</quantity></test>"), &w)
	assert.NoError(t, err)
	assert.Equal(t, int64(1500), w.Quantity.Int64())
}
