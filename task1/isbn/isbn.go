// Package isbn validates ISBN-10 numbers and calculates their check digits.
package isbn

// Clean removes hyphens and spaces from s.
func Clean(s string) string {
	var result []byte
	for i := 0; i < len(s); i++ {
		if s[i] != '-' && s[i] != ' ' {
			result = append(result, s[i])
		}
	}
	return string(result)
}

// Valid10 reports whether s is a valid ISBN-10, accepting X or x at the end.
func Valid10(s string) bool {
	s = Clean(s)
	if len(s) != 10 {
		return false
	}
	want, ok := checkDigit(s[:9])
	last := s[9]
	if last == 'x' {
		last = 'X'
	}
	return ok && last == want
}

// CheckDigit returns the final character or false if the cleaned input
// does not consist of exactly nine decimal digits.
func CheckDigit(first9 string) (byte, bool) {
	return checkDigit(Clean(first9))
}

// checkDigit expects the separators to have already been removed.
func checkDigit(digits string) (byte, bool) {
	if len(digits) != 9 {
		return 0, false
	}
	sum := 0
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return 0, false
		}
		sum += (10 - i) * int(digits[i]-'0')
	}
	// The last character has weight 1 and completes a multiple of 11.
	value := (11 - sum%11) % 11
	if value == 10 {
		return 'X', true
	}
	return '0' + byte(value), true
}
