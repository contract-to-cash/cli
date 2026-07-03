package scaffold

import (
	"fmt"
	"strings"
)

// SupportedCurrencies lists the currency codes that exist as shared.Currency
// constants in contract-to-cash/core (domain/shared/money.go). Generated code
// references shared.Currency<CODE>, so only these codes compile.
var SupportedCurrencies = []string{"JPY", "USD", "EUR"}

// DefaultCurrency is used when no currency is specified.
const DefaultCurrency = "JPY"

// NormalizeCurrency validates a currency code against SupportedCurrencies and
// returns its canonical (upper-case) form. An empty input falls back to
// DefaultCurrency.
func NormalizeCurrency(c string) (string, error) {
	c = strings.TrimSpace(c)
	if c == "" {
		return DefaultCurrency, nil
	}
	up := strings.ToUpper(c)
	for _, s := range SupportedCurrencies {
		if s == up {
			return up, nil
		}
	}
	return "", fmt.Errorf("unsupported currency %q: must be one of %s (currencies defined in core's shared package)",
		c, strings.Join(SupportedCurrencies, ", "))
}
