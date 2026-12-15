// Package tiktoken is a Go port of the parts of OpenAI's tiktoken that the
// tester needs to work out expected answers: loading ranks, byte-pair merging,
// the r50k_base and cl100k_base split patterns, special tokens, and Python's
// errors="replace" UTF-8 decoding. Its tests check it against answers recorded
// from tiktoken itself (see testdata/record_answers.py).
package tiktoken

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Token is one entry of a .tiktoken file.
type Token struct {
	Bytes []byte
	Rank  int
}

// Vocabulary maps byte sequences to ranks and back.
type Vocabulary struct {
	Tokens  []Token
	ranks   map[string]int
	decoder map[int][]byte
}

func NewVocabulary(tokens []Token) *Vocabulary {
	v := &Vocabulary{Tokens: tokens, ranks: map[string]int{}, decoder: map[int][]byte{}}
	for _, t := range tokens {
		v.ranks[string(t.Bytes)] = t.Rank
		v.decoder[t.Rank] = t.Bytes
	}
	return v
}

// ParseTiktokenFile reads the `<base64 token> <rank>` lines of a .tiktoken file.
func ParseTiktokenFile(contents []byte) (*Vocabulary, error) {
	tokens := []Token{}
	for i, line := range bytes.Split(contents, []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		fields := strings.Fields(string(line))
		if len(fields) != 2 {
			return nil, fmt.Errorf("line %d: expected 2 fields, got %d", i+1, len(fields))
		}
		b, err := base64.StdEncoding.DecodeString(fields[0])
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		rank, err := strconv.Atoi(fields[1])
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		tokens = append(tokens, Token{Bytes: b, Rank: rank})
	}
	return NewVocabulary(tokens), nil
}

// Serialize writes the vocabulary in .tiktoken format, one line per token, in
// the order of v.Tokens.
func (v *Vocabulary) Serialize() []byte {
	var buf bytes.Buffer
	for _, t := range v.Tokens {
		fmt.Fprintf(&buf, "%s %d\n", base64.StdEncoding.EncodeToString(t.Bytes), t.Rank)
	}
	return buf.Bytes()
}

// NVocab is the highest rank plus one, as tiktoken's n_vocab (without special tokens).
func (v *Vocabulary) NVocab() int {
	max := -1
	for _, t := range v.Tokens {
		if t.Rank > max {
			max = t.Rank
		}
	}
	return max + 1
}

func (v *Vocabulary) Rank(b []byte) (int, bool) {
	r, ok := v.ranks[string(b)]
	return r, ok
}

func (v *Vocabulary) MustRank(b []byte) int {
	r, ok := v.ranks[string(b)]
	if !ok {
		panic(fmt.Sprintf("%q is not a token", b))
	}
	return r
}

func (v *Vocabulary) TokenBytes(rank int) ([]byte, bool) {
	b, ok := v.decoder[rank]
	return b, ok
}

// DecodeBytes joins the bytes of the given tokens.
func (v *Vocabulary) DecodeBytes(ids []int) []byte {
	out := []byte{}
	for _, id := range ids {
		b, ok := v.decoder[id]
		if !ok {
			panic(fmt.Sprintf("unknown token id %d", id))
		}
		out = append(out, b...)
	}
	return out
}

// SortedByRank returns the tokens ordered by rank.
func (v *Vocabulary) SortedByRank() []Token {
	out := append([]Token{}, v.Tokens...)
	sort.Slice(out, func(i, j int) bool { return out[i].Rank < out[j].Rank })
	return out
}
