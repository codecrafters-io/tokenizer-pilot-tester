package internal

import (
	"fmt"
	"strings"

	"github.com/codecrafters-io/tester-utils/random"
	"github.com/codecrafters-io/tokenizer-pilot-tester/internal/tiktoken"
)

var vocabWords = []string{
	"token", "merge", "vocab", "byte", "pair", "rank", "text", "split", "piece", "model",
	"river", "stone", "cloud", "light", "night", "paper", "music", "house", "table", "green",
	"orbit", "maple", "tiger", "lemon", "storm", "glass", "honey", "pilot", "comet", "delta",
}

var vocabNameParts = []string{"amber", "basil", "cedar", "dune", "ember", "fjord", "grove", "heron", "iris", "juniper", "kestrel", "lotus"}

// randomVocabName is a random encoding name, so a hard-coded file name fails.
func randomVocabName() string {
	return fmt.Sprintf("%s_%s", random.RandomElementFromArray(vocabNameParts), random.RandomElementFromArray([]string{"base", "mini", "test", "small"}))
}

// multi-byte characters by UTF-8 length
var charsByLength = map[int][]string{
	2: {"é", "ñ", "ü", "ç", "ß", "ø"},
	3: {"你", "好", "世", "界", "東", "京", "€"},
	4: {"😀", "🙂", "🚀", "🎉", "🌍"},
}

// splitChar is a multi-byte character whose bytes are spread over two tokens.
type splitChar struct {
	Char string
	Head []byte
	Tail []byte
}

// syntheticVocab is a small vocabulary made of whole words, words with a
// leading space, and characters cut across two tokens.
type syntheticVocab struct {
	Name   string
	Vocab  *tiktoken.Vocabulary
	Words  []string
	Spaced []string
	Splits map[int]splitChar // by the character's UTF-8 length
}

type syntheticVocabOptions struct {
	words, spaced int
	splitLengths  []int // a character of each of these UTF-8 lengths is cut across two tokens
	rankGaps      bool  // ranks skip numbers
	shuffleLines  bool  // lines aren't in rank order
}

func newSyntheticVocab(opts syntheticVocabOptions) *syntheticVocab {
	sv := &syntheticVocab{Name: randomVocabName(), Splits: map[int]splitChar{}}
	words := random.RandomElementsFromArray(vocabWords, opts.words+opts.spaced)
	sv.Words = words[:opts.words]
	for _, w := range words[opts.words:] {
		sv.Spaced = append(sv.Spaced, " "+w)
	}
	tokens := [][]byte{}
	for _, w := range append(append([]string{}, sv.Words...), sv.Spaced...) {
		tokens = append(tokens, []byte(w))
	}
	used := map[string]bool{}
	for _, n := range opts.splitLengths {
		// Pick a character whose halves aren't tokens already (東 and ñ both end in \xb1).
		for {
			c := random.RandomElementFromArray(charsByLength[n])
			cut := (n + 1) / 2
			sc := splitChar{Char: c, Head: []byte(c)[:cut], Tail: []byte(c)[cut:]}
			if used[string(sc.Head)] || used[string(sc.Tail)] {
				continue
			}
			used[string(sc.Head)], used[string(sc.Tail)] = true, true
			sv.Splits[n] = sc
			tokens = append(tokens, sc.Head, sc.Tail)
			break
		}
	}
	tokens = random.ShuffleArray(tokens)

	ranks := make([]int, len(tokens))
	next := 0
	for i := range tokens {
		if opts.rankGaps && random.RandomInt(0, 3) == 0 {
			next += random.RandomInt(1, 5)
		}
		ranks[i] = next
		next++
	}
	entries := []tiktoken.Token{}
	for i, t := range tokens {
		entries = append(entries, tiktoken.Token{Bytes: t, Rank: ranks[i]})
	}
	if opts.shuffleLines {
		// Keep shuffling until the highest rank isn't on the last line.
		for entries[len(entries)-1].Rank == next-1 {
			entries = random.ShuffleArray(entries)
		}
	}
	sv.Vocab = tiktoken.NewVocabulary(entries)
	return sv
}

func (sv *syntheticVocab) id(s string) int { return sv.Vocab.MustRank([]byte(s)) }

func (sv *syntheticVocab) idOf(b []byte) int { return sv.Vocab.MustRank(b) }

// describe explains a token id of this vocabulary in failure messages.
func describeVocabToken(v *tiktoken.Vocabulary) describeToken {
	return func(id int) string {
		if b, ok := v.TokenBytes(id); ok {
			return formatBytes(b)
		}
		return "not a token in the vocabulary"
	}
}

func describeEncodingToken(e *tiktoken.Encoding) describeToken {
	return func(id int) string {
		if b, ok := e.Vocab.TokenBytes(id); ok {
			return formatBytes(b)
		}
		for tok, r := range e.SpecialTokens {
			if r == id {
				return "special token " + tok
			}
		}
		return fmt.Sprintf("not a token in %s", e.Name)
	}
}

// shuffledBytes returns the 256 byte values in a random order, so a single
// byte's rank is never its byte value.
func shuffledBytes() []byte {
	order := make([]byte, 256)
	for i := range order {
		order[i] = byte(i)
	}
	for {
		order = random.ShuffleArray(order)
		fixed := false
		for _, c := range "abcdefghijklmnopqrstuvwxyz" {
			if order[c] == byte(c) {
				fixed = true
			}
		}
		if !fixed {
			return order
		}
	}
}

// mergeVocabulary is the 256 single bytes in a shuffled order plus the given
// tokens, ranked from 256 in the order given.
func mergeVocabulary(extra []string) *tiktoken.Vocabulary {
	tokens := []tiktoken.Token{}
	for rank, b := range shuffledBytes() {
		tokens = append(tokens, tiktoken.Token{Bytes: []byte{b}, Rank: rank})
	}
	for i, e := range extra {
		tokens = append(tokens, tiktoken.Token{Bytes: []byte(e), Rank: 256 + i})
	}
	return tiktoken.NewVocabulary(tokens)
}

func randomLetters(n int, exclude string) string {
	letters := []rune{}
	for _, c := range "abcdefghijklmnopqrstuvwxyz" {
		if !strings.ContainsRune(exclude, c) {
			letters = append(letters, c)
		}
	}
	return string(random.RandomElementsFromArray(letters, n))
}
