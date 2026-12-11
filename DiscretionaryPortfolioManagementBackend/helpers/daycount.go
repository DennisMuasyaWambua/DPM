package helpers

import "github.com/shopspring/decimal"

// DayCountDivisor returns the denominator used to convert an annual rate
// into a per-day rate under the given day-count convention.
func DayCountDivisor(basis string) decimal.Decimal {
	if basis == "ACT_360" || basis == "30_360" {
		return decimal.NewFromInt(360)
	}
	return decimal.NewFromInt(365)
}
