package leql

// validTimesliceCount requires an exact whole-number value in [1, 200],
// without rounding or allocating a potentially enormous power of ten. The
// lexer has already validated the NUMBER syntax. Exponents saturate well
// beyond the maximum input length, which preserves the comparison result.
func validTimesliceCount(text string, budget *parseBudget) bool {
	if text == "" || text[0] == '-' {
		return false
	}
	if text[0] == '+' {
		text = text[1:]
	}
	end := 0
	for end < len(text) && text[end] != 'e' && text[end] != 'E' {
		budget.step()
		end++
	}
	exponent := 0
	if end < len(text) {
		index := end + 1
		negative := false
		if index < len(text) && (text[index] == '+' || text[index] == '-') {
			negative = text[index] == '-'
			index++
		}
		for ; index < len(text); index++ {
			budget.step()
			if exponent < 1_000_000 {
				exponent = exponent*10 + int(text[index]-'0')
				if exponent > 1_000_000 {
					exponent = 1_000_000
				}
			}
		}
		if negative {
			exponent = -exponent
		}
	}
	before, zeros, prefix, prefixDigits := 0, 0, 0, 0
	decimal, significant, restNonzero := false, false, false
	digits, lastNonzero := 0, 0
	for i := 0; i < end; i++ {
		budget.step()
		c := text[i]
		if c == '.' {
			decimal = true
			continue
		}
		if !decimal {
			before++
		}
		if !significant && c == '0' {
			zeros++
			continue
		}
		significant = true
		digits++
		if c != '0' {
			lastNonzero = digits
		}
		if prefixDigits < 3 {
			prefix = prefix*10 + int(c-'0')
			prefixDigits++
		} else if c != '0' {
			restNonzero = true
		}
	}
	if !significant {
		return false
	}
	order := before - zeros + exponent
	// Digits after the adjusted decimal point must all be zero. Tracking
	// the last nonzero significant digit makes exponent forms exact without
	// materializing or rounding a decimal value.
	if order < 1 || order > 3 || lastNonzero > order {
		return false
	}
	if order < 3 {
		return true
	}
	for prefixDigits < 3 {
		prefix *= 10
		prefixDigits++
	}
	return prefix < 200 || (prefix == 200 && !restNonzero)
}
