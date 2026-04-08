package utils

import "strings"

func ContainsOnly(s string, f func(rune) bool) bool {
	for _, r := range s {
		if !f(r) {
			return false
		}
	}
	return true
}

func IsBlank(s string) bool {
	return strings.TrimSpace(s) == ""
}

func Clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
