package detect

import (
	"strconv"
	"strings"
)

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r >= '\u0660' && r <= '\u0669':
			b.WriteRune('0' + (r - '\u0660'))
		case r >= '\u06F0' && r <= '\u06F9':
			b.WriteRune('0' + (r - '\u06F0'))
		}
	}
	return b.String()
}

func luhn(s string) bool {
	if len(s) < 2 {
		return false
	}
	sum := 0
	alt := false
	for i := len(s) - 1; i >= 0; i-- {
		n := int(s[i] - '0')
		if n < 0 || n > 9 {
			return false
		}
		if alt {
			n *= 2
			if n > 9 {
				n -= 9
			}
		}
		sum += n
		alt = !alt
	}
	return sum%10 == 0
}

func cardValid(s string) bool {
	d := digitsOnly(s)
	if len(d) < 13 || len(d) > 19 {
		return false
	}
	return luhn(d)
}

func ibanValid(s string) bool {
	s = strings.ToUpper(strings.ReplaceAll(s, " ", ""))
	if len(s) < 15 || len(s) > 34 {
		return false
	}
	if s[0] < 'A' || s[0] > 'Z' || s[1] < 'A' || s[1] > 'Z' {
		return false
	}
	if s[2] < '0' || s[2] > '9' || s[3] < '0' || s[3] > '9' {
		return false
	}
	rearranged := s[4:] + s[:4]
	rem := 0
	for _, r := range rearranged {
		switch {
		case r >= '0' && r <= '9':
			rem = (rem*10 + int(r-'0')) % 97
		case r >= 'A' && r <= 'Z':
			rem = (rem*100 + int(r-'A') + 10) % 97
		default:
			return false
		}
	}
	return rem == 1
}

var verhoeffD = [10][10]int{
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
	{1, 2, 3, 4, 0, 6, 7, 8, 9, 5},
	{2, 3, 4, 0, 1, 7, 8, 9, 5, 6},
	{3, 4, 0, 1, 2, 8, 9, 5, 6, 7},
	{4, 0, 1, 2, 3, 9, 5, 6, 7, 8},
	{5, 9, 8, 7, 6, 0, 4, 3, 2, 1},
	{6, 5, 9, 8, 7, 1, 0, 4, 3, 2},
	{7, 6, 5, 9, 8, 2, 1, 0, 4, 3},
	{8, 7, 6, 5, 9, 3, 2, 1, 0, 4},
	{9, 8, 7, 6, 5, 4, 3, 2, 1, 0},
}

var verhoeffP = [8][10]int{
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
	{1, 5, 7, 6, 2, 8, 3, 0, 9, 4},
	{5, 8, 0, 3, 7, 9, 6, 1, 4, 2},
	{8, 9, 1, 6, 0, 4, 3, 5, 2, 7},
	{9, 4, 5, 3, 1, 2, 6, 8, 7, 0},
	{4, 2, 8, 6, 5, 7, 3, 9, 0, 1},
	{2, 7, 9, 3, 8, 0, 6, 4, 1, 5},
	{7, 0, 4, 6, 9, 1, 3, 2, 5, 8},
}

func verhoeff(s string) bool {
	c := 0
	for i := 0; i < len(s); i++ {
		d := int(s[len(s)-1-i] - '0')
		if d < 0 || d > 9 {
			return false
		}
		c = verhoeffD[c][verhoeffP[i%8][d]]
	}
	return c == 0
}

func aadhaarValid(s string) bool {
	d := digitsOnly(s)
	if len(d) != 12 || d[0] < '2' || d[0] > '9' {
		return false
	}
	return verhoeff(d)
}

func cpfValid(s string) bool {
	d := digitsOnly(s)
	if len(d) != 11 {
		return false
	}
	if strings.Count(d, string(d[0])) == 11 {
		return false
	}
	calc := func(n int) int {
		sum := 0
		for i := 0; i < n; i++ {
			sum += int(d[i]-'0') * (n + 1 - i)
		}
		r := sum % 11
		if r < 2 {
			return 0
		}
		return 11 - r
	}
	return calc(9) == int(d[9]-'0') && calc(10) == int(d[10]-'0')
}

func ninoValid(s string) bool {
	s = strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(s, " ", ""), "-", ""))
	if len(s) != 9 {
		return false
	}
	badFirst := "DFIQUV"
	badSecond := "DFIOQUV"
	if strings.ContainsRune(badFirst, rune(s[0])) || strings.ContainsRune(badSecond, rune(s[1])) {
		return false
	}
	if s[8] < 'A' || s[8] > 'D' {
		return false
	}
	for i := 2; i < 8; i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func ssnValid(s string) bool {
	d := digitsOnly(s)
	if len(d) != 9 {
		return false
	}
	area, _ := strconv.Atoi(d[:3])
	group, _ := strconv.Atoi(d[3:5])
	serial, _ := strconv.Atoi(d[5:])
	return area != 0 && area != 666 && area < 900 && group != 0 && serial != 0
}

func emiratesValid(s string) bool {
	d := digitsOnly(s)
	return len(d) == 15 && strings.HasPrefix(d, "784") && luhn(d)
}

func saudiValid(s string) bool {
	d := digitsOnly(s)
	return len(d) == 10 && (d[0] == '1' || d[0] == '2') && luhn(d)
}

func qatarValid(s string) bool {
	d := digitsOnly(s)
	return len(d) == 11 && (d[0] == '2' || d[0] == '3')
}

func egyptValid(s string) bool {
	d := digitsOnly(s)
	if len(d) != 14 || (d[0] != '2' && d[0] != '3') {
		return false
	}
	mm, _ := strconv.Atoi(d[3:5])
	dd, _ := strconv.Atoi(d[5:7])
	gov, _ := strconv.Atoi(d[7:9])
	if mm < 1 || mm > 12 || dd < 1 || dd > 31 {
		return false
	}
	if !((gov >= 1 && gov <= 35) || gov == 88) {
		return false
	}
	return true
}

func phoneValid(s string) bool {
	d := digitsOnly(s)
	if strings.HasPrefix(d, "00") {
		d = d[2:]
	}
	return len(d) >= 8 && len(d) <= 15
}
