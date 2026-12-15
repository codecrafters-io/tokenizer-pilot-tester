package tiktoken

import (
	_ "embed"
	"fmt"
	"sort"
	"strings"
	"sync"
)

//go:embed data/r50k_base.tiktoken
var r50kFile []byte

//go:embed data/cl100k_base.tiktoken
var cl100kFile []byte

// Encoding is a vocabulary with its split pattern and special tokens.
type Encoding struct {
	Name          string
	File          []byte
	Vocab         *Vocabulary
	Split         func(string) []string
	SpecialTokens map[string]int
}

var (
	r50kOnce, cl100kOnce sync.Once
	r50k, cl100k         *Encoding
)

func load(name string, file []byte, split func(string) []string, specials map[string]int) *Encoding {
	v, err := ParseTiktokenFile(file)
	if err != nil {
		panic(err)
	}
	return &Encoding{Name: name, File: file, Vocab: v, Split: split, SpecialTokens: specials}
}

func R50kBase() *Encoding {
	r50kOnce.Do(func() {
		r50k = load("r50k_base", r50kFile, SplitR50k, map[string]int{"<|endoftext|>": 50256})
	})
	return r50k
}

func Cl100kBase() *Encoding {
	cl100kOnce.Do(func() {
		cl100k = load("cl100k_base", cl100kFile, SplitCl100k, map[string]int{
			"<|endoftext|>":   100257,
			"<|fim_prefix|>":  100258,
			"<|fim_middle|>":  100259,
			"<|fim_suffix|>":  100260,
			"<|endofprompt|>": 100276,
		})
	})
	return cl100k
}

// EncodeOrdinary splits text with the encoding's pattern and merges each piece.
func (e *Encoding) EncodeOrdinary(text string) []int {
	ids := []int{}
	for _, piece := range e.Split(text) {
		ids = append(ids, e.Vocab.EncodeSinglePiece([]byte(piece))...)
	}
	return ids
}

// DisallowedSpecialError is tiktoken's ValueError for special token text that
// isn't allowed.
type DisallowedSpecialError struct{ Token string }

func (e DisallowedSpecialError) Error() string {
	return fmt.Sprintf("Encountered text corresponding to disallowed special token %s.", PythonRepr(e.Token))
}

// PythonRepr quotes s the way Python's repr does for plain ASCII text.
func PythonRepr(s string) string {
	if strings.Contains(s, "'") && !strings.Contains(s, `"`) {
		return `"` + s + `"`
	}
	return "'" + strings.ReplaceAll(s, "'", `\'`) + "'"
}

// findSpecial returns the leftmost occurrence in text of any token in set.
func findSpecial(text string, set map[string]bool) (int, string) {
	bestPos, best := -1, ""
	for tok := range set {
		if p := strings.Index(text, tok); p >= 0 && (bestPos == -1 || p < bestPos || (p == bestPos && len(tok) > len(best))) {
			bestPos, best = p, tok
		}
	}
	return bestPos, best
}

// Encode is tiktoken's encode. allowed and disallowed are sets of special
// token strings; disallowedAll means every special token not allowed.
func (e *Encoding) Encode(text string, allowed map[string]bool, disallowedAll bool) ([]int, error) {
	if disallowedAll {
		disallowed := map[string]bool{}
		for tok := range e.SpecialTokens {
			if !allowed[tok] {
				disallowed[tok] = true
			}
		}
		if pos, tok := findSpecial(text, disallowed); pos >= 0 {
			return nil, DisallowedSpecialError{Token: tok}
		}
	}
	ids := []int{}
	for {
		pos, tok := findSpecial(text, allowed)
		if pos < 0 {
			return append(ids, e.EncodeOrdinary(text)...), nil
		}
		ids = append(ids, e.EncodeOrdinary(text[:pos])...)
		ids = append(ids, e.SpecialTokens[tok])
		text = text[pos+len(tok):]
	}
}

// AllSpecial returns the set of all special tokens, sorted for logging.
func (e *Encoding) AllSpecial() map[string]bool {
	out := map[string]bool{}
	for tok := range e.SpecialTokens {
		out[tok] = true
	}
	return out
}

func (e *Encoding) SpecialTokenNames() []string {
	names := []string{}
	for tok := range e.SpecialTokens {
		names = append(names, tok)
	}
	sort.Strings(names)
	return names
}

// Decode joins the tokens' bytes, special tokens included, and decodes them
// with errors="replace".
func (e *Encoding) DecodeBytes(ids []int) []byte {
	out := []byte{}
	for _, id := range ids {
		if b, ok := e.Vocab.TokenBytes(id); ok {
			out = append(out, b...)
			continue
		}
		found := false
		for tok, r := range e.SpecialTokens {
			if r == id {
				out = append(out, tok...)
				found = true
			}
		}
		if !found {
			panic(fmt.Sprintf("unknown token id %d", id))
		}
	}
	return out
}
