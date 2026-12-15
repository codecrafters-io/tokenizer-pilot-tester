package tiktoken

import (
	"unicode"
	"unicode/utf8"
)

// The split patterns, as tiktoken's openai_public.py defines them. The
// splitters below follow them by hand because Go's regexp has no lookahead
// and no possessive quantifiers.
const R50kPattern = `'(?:[sdmt]|ll|ve|re)| ?\p{L}++| ?\p{N}++| ?[^\s\p{L}\p{N}]++|\s++$|\s+(?!\S)|\s`
const Cl100kPattern = `'(?i:[sdmt]|ll|ve|re)|[^\r\n\p{L}\p{N}]?+\p{L}++|\p{N}{1,3}+| ?[^\s\p{L}\p{N}]++[\r\n]*+|\s++$|\s*[\r\n]|\s+(?!\S)|\s`

func isLetter(r rune) bool  { return unicode.IsLetter(r) }
func isNumber(r rune) bool  { return unicode.IsNumber(r) }
func isSpace(r rune) bool   { return unicode.IsSpace(r) }
func isNewline(r rune) bool { return r == '\r' || r == '\n' }
func isOther(r rune) bool   { return !isSpace(r) && !isLetter(r) && !isNumber(r) }

func decodeRunes(text string) []rune { return []rune(text) }

// runWhile returns the end of the run starting at i of runes matching f.
func runWhile(rs []rune, i int, f func(rune) bool) int {
	for i < len(rs) && f(rs[i]) {
		i++
	}
	return i
}

func foldEq(r rune, lower rune) bool {
	if unicode.ToLower(r) == lower {
		return true
	}
	return lower == 's' && r == 'ſ'
}

// contraction matches '(?:[sdmt]|ll|ve|re) at i, case-insensitively if fold is set.
func contraction(rs []rune, i int, fold bool) int {
	if rs[i] != '\'' || i+1 >= len(rs) {
		return 0
	}
	eq := func(r rune, c rune) bool {
		if fold {
			return foldEq(r, c)
		}
		return r == c
	}
	for _, c := range "sdmt" {
		if eq(rs[i+1], c) {
			return 2
		}
	}
	if i+2 < len(rs) {
		for _, pair := range []string{"ll", "ve", "re"} {
			p := []rune(pair)
			if eq(rs[i+1], p[0]) && eq(rs[i+2], p[1]) {
				return 3
			}
		}
	}
	return 0
}

// whitespace handles the shared tail of both patterns: \s++$|\s+(?!\S)|\s, with
// cl100k's \s*[\r\n] in between when newlines is set.
func whitespace(rs []rune, i int, newlines bool) int {
	end := runWhile(rs, i, isSpace)
	if end == len(rs) {
		return end - i
	}
	if newlines {
		for k := end - 1; k >= i; k-- {
			if isNewline(rs[k]) {
				return k + 1 - i
			}
		}
	}
	if end-i >= 2 {
		return end - i - 1
	}
	return 1
}

func r50kMatch(rs []rune, i int) int {
	if n := contraction(rs, i, false); n > 0 {
		return n
	}
	start := i
	if rs[i] == ' ' && i+1 < len(rs) {
		start = i + 1
	}
	for _, class := range []func(rune) bool{isLetter, isNumber, isOther} {
		if class(rs[start]) {
			return runWhile(rs, start, class) - i
		}
		if start != i && class(rs[i]) {
			return runWhile(rs, i, class) - i
		}
	}
	return whitespace(rs, i, false)
}

func cl100kMatch(rs []rune, i int) int {
	if n := contraction(rs, i, true); n > 0 {
		return n
	}
	if isLetter(rs[i]) {
		return runWhile(rs, i, isLetter) - i
	}
	if !isNewline(rs[i]) && !isNumber(rs[i]) && i+1 < len(rs) && isLetter(rs[i+1]) {
		return runWhile(rs, i+1, isLetter) - i
	}
	if isNumber(rs[i]) {
		end := i + 1
		for end < len(rs) && end < i+3 && isNumber(rs[end]) {
			end++
		}
		return end - i
	}
	start := -1
	if rs[i] == ' ' && i+1 < len(rs) && isOther(rs[i+1]) {
		start = i + 1
	} else if isOther(rs[i]) {
		start = i
	}
	if start >= 0 {
		end := runWhile(rs, start, isOther)
		return runWhile(rs, end, isNewline) - i
	}
	return whitespace(rs, i, true)
}

func split(text string, match func([]rune, int) int) []string {
	rs := decodeRunes(text)
	pieces := []string{}
	for i := 0; i < len(rs); {
		n := match(rs, i)
		pieces = append(pieces, string(rs[i:i+n]))
		i += n
	}
	return pieces
}

// SplitR50k splits text the way r50k_base's (GPT-2's) pattern does.
func SplitR50k(text string) []string { return split(text, r50kMatch) }

// SplitCl100k splits text the way cl100k_base's (GPT-4's) pattern does.
func SplitCl100k(text string) []string { return split(text, cl100kMatch) }

var _ = utf8.RuneError
