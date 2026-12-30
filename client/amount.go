package client

import (
	"fmt"
	"math/big"
	"strings"
)

// ParseAmount converts a decimal string such as "12.50" to token base units.
func ParseAmount(s string, decimals uint8) (*big.Int, error) {
	whole, frac, _ := strings.Cut(strings.TrimSpace(s), ".")
	if whole == "" {
		whole = "0"
	}
	digits := whole + frac
	if strings.Trim(digits, "0123456789") != "" || len(whole) > 60 {
		return nil, fmt.Errorf("invalid amount %q", s)
	}
	if len(frac) > int(decimals) {
		return nil, fmt.Errorf("amount %q has more than %d decimals", s, decimals)
	}
	n, ok := new(big.Int).SetString(digits+strings.Repeat("0", int(decimals)-len(frac)), 10)
	if !ok {
		return nil, fmt.Errorf("invalid amount %q", s)
	}
	return n, nil
}

// FormatAmount is the inverse of ParseAmount, without trailing zeros.
func FormatAmount(n *big.Int, decimals uint8) string {
	s := new(big.Int).Abs(n).String()
	if pad := int(decimals) + 1 - len(s); pad > 0 {
		s = strings.Repeat("0", pad) + s
	}
	whole, frac := s[:len(s)-int(decimals)], strings.TrimRight(s[len(s)-int(decimals):], "0")
	if frac != "" {
		whole += "." + frac
	}
	if n.Sign() < 0 {
		whole = "-" + whole
	}
	return whole
}
