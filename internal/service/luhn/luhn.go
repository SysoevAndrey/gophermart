package luhn

func IsValid(value []byte) bool {
	if len(value) < 2 {
		return false
	}

	parity := len(value) % 2
	sum := 0

	for i, b := range value {
		d, isDigit := parseASCIIDigit(b)
		if !isDigit {
			return false
		}

		if i%2 == parity {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}

		sum += d
	}

	return sum%10 == 0
}

func parseASCIIDigit(b byte) (int, bool) {
	if b >= '0' && b <= '9' {
		return int(b - '0'), true
	}
	return 0, false
}
