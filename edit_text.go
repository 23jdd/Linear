package ui

import "unicode/utf8"

// UTF-8 byte offsets are the public editor index unit. Browser indices are
// UTF-16 code units. Reject caller indices that split a UTF-8 code point.
func editByteBoundary(text string, index int) bool {
	return index >= 0 && index <= len(text) && (index == len(text) || utf8.RuneStart(text[index]))
}

func editUTF16Offset(text string, index int) int {
	if !editByteBoundary(text, index) {
		panic("ui: edit index must be a valid UTF-8 byte boundary")
	}
	units := 0
	for _, r := range text[:index] {
		units++
		if r > 0xffff {
			units++
		}
	}
	return units
}

// When a browser reports the midpoint of a surrogate pair, round to a valid
// scalar boundary. Never produce a byte index in the middle of a rune.
func editByteOffset(text string, units int, roundUp bool) int {
	if units <= 0 {
		return 0
	}
	for i, r := range text {
		n := 1
		if r > 0xffff {
			n = 2
		}
		if units < n {
			if roundUp {
				return i + utf8.RuneLen(r)
			}
			return i
		}
		units -= n
		if units == 0 {
			return i + utf8.RuneLen(r)
		}
	}
	return len(text)
}

func editRange(text string, start, end int) {
	if start > end || !editByteBoundary(text, start) || !editByteBoundary(text, end) {
		panic("ui: invalid edit range (expected UTF-8 byte boundaries)")
	}
}

// diffEdit finds one contiguous replacement without splitting UTF-8 runes.
// Prefer a browser's pre-input selection when it explains the resulting text,
// which disambiguates repeated characters and identical replacements.
func diffEdit(old, next string, start, end int, kind string) (int, int, string) {
	try := func(a, b int) (string, bool) {
		if a > b || !editByteBoundary(old, a) || !editByteBoundary(old, b) {
			return "", false
		}
		last := len(next) - (len(old) - b)
		if a > last || !editByteBoundary(next, a) || !editByteBoundary(next, last) {
			return "", false
		}
		if old[:a] != next[:a] || old[b:] != next[last:] {
			return "", false
		}
		return next[a:last], true
	}
	if start == end && len(next) < len(old) {
		delta := len(old) - len(next)
		if kind == "deleteContentBackward" || kind == "deleteWordBackward" || kind == "deleteSoftLineBackward" || kind == "deleteHardLineBackward" {
			if s, ok := try(start-delta, end); ok {
				return start - delta, end, s
			}
		} else if kind == "deleteContentForward" || kind == "deleteWordForward" || kind == "deleteSoftLineForward" || kind == "deleteHardLineForward" {
			if s, ok := try(start, end+delta); ok {
				return start, end + delta, s
			}
		}
	}
	if s, ok := try(start, end); ok {
		return start, end, s
	}
	a := 0
	for a < len(old) && a < len(next) {
		r1, n1 := utf8.DecodeRuneInString(old[a:])
		r2, n2 := utf8.DecodeRuneInString(next[a:])
		if r1 != r2 || n1 != n2 {
			break
		}
		a += n1
	}
	b, c := len(old), len(next)
	for b > a && c > a {
		r1, n1 := utf8.DecodeLastRuneInString(old[a:b])
		r2, n2 := utf8.DecodeLastRuneInString(next[a:c])
		if r1 != r2 || n1 != n2 {
			break
		}
		b -= n1
		c -= n2
	}
	return a, b, next[a:c]
}
