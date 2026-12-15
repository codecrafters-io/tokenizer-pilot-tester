package tiktoken

import "strings"

// DecodeReplace decodes b as UTF-8 the way Python's
// bytes.decode("utf-8", errors="replace") does: each maximal subpart of an
// ill-formed sequence becomes one U+FFFD.
func DecodeReplace(b []byte) string {
	var sb strings.Builder
	i := 0
	for i < len(b) {
		n, valid := nextSequence(b[i:])
		if valid {
			sb.Write(b[i : i+n])
		} else {
			sb.WriteRune('�')
		}
		i += n
	}
	return sb.String()
}

// nextSequence returns the length of the well-formed sequence at the start of
// b, or the length of its maximal invalid subpart (at least 1), following
// Table 3-7 of the Unicode standard.
func nextSequence(b []byte) (int, bool) {
	c := b[0]
	var need int
	lo, hi := byte(0x80), byte(0xBF)
	switch {
	case c < 0x80:
		return 1, true
	case c >= 0xC2 && c <= 0xDF:
		need = 1
	case c == 0xE0:
		need, lo = 2, 0xA0
	case c >= 0xE1 && c <= 0xEC, c == 0xEE, c == 0xEF:
		need = 2
	case c == 0xED:
		need, hi = 2, 0x9F
	case c == 0xF0:
		need, lo = 3, 0x90
	case c >= 0xF1 && c <= 0xF3:
		need = 3
	case c == 0xF4:
		need, hi = 3, 0x8F
	default:
		return 1, false
	}
	for k := 1; k <= need; k++ {
		if k >= len(b) {
			return k, false
		}
		l, h := byte(0x80), byte(0xBF)
		if k == 1 {
			l, h = lo, hi
		}
		if b[k] < l || b[k] > h {
			return k, false
		}
	}
	return need + 1, true
}

// IsValidUTF8 reports whether b decodes without replacement.
func IsValidUTF8(b []byte) bool {
	for i := 0; i < len(b); {
		n, ok := nextSequence(b[i:])
		if !ok {
			return false
		}
		i += n
	}
	return true
}
