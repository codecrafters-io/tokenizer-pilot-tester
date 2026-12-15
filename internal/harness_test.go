package internal

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/codecrafters-io/tester-utils/random"
	"github.com/codecrafters-io/tokenizer-pilot-tester/internal/tiktoken"
)

func initRandom(t *testing.T) {
	t.Setenv("CODECRAFTERS_RANDOM_SEED", "42")
	random.Init()
}

func TestParseIds(t *testing.T) {
	for in, want := range map[string][]int{"1 2 3\n": {1, 2, 3}, "7": {7}, "\n": {}, "10  20\n": {10, 20}} {
		got, err := parseIds([]byte(in))
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("parseIds(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	if _, err := parseIds([]byte("1 None\n")); err == nil {
		t.Errorf("parseIds should reject non-integers")
	}
}

func TestCompareIds(t *testing.T) {
	describe := func(id int) string { return "tok" }
	if msg := compareIds([]int{1, 2}, []int{1, 2}, describe); msg != "" {
		t.Errorf("equal ids reported as different: %s", msg)
	}
	cases := []struct {
		expected, actual []int
		want             string
	}{
		{[]int{1, 2, 3}, []int{1, 5, 3}, "position 2: expected 2 (tok), got 5 (tok)"},
		{[]int{1, 2, 3}, []int{1, 2}, "position 3: your output stopped after 2 ids"},
		{[]int{1}, []int{1, 9}, "position 2: expected 1 ids, but your output continues with 9"},
	}
	for _, c := range cases {
		if msg := compareIds(c.expected, c.actual, describe); !strings.Contains(msg, c.want) {
			t.Errorf("compareIds(%v, %v) = %q; want it to contain %q", c.expected, c.actual, msg, c.want)
		}
	}
}

func TestShellQuote(t *testing.T) {
	cases := map[string]string{
		"n_vocab":                "n_vocab",
		"hello world":            "'hello world'",
		"I'll":                   `$'I\'ll'`,
		"today\n  \n":            `$'today\n  \n'`,
		"--allowed_special=all":  "--allowed_special=all",
		"<|endoftext|>":          "'<|endoftext|>'",
		"a\r\nb\tc\u0085":          `$'a\r\nb\tc\u0085'`,
		"":                       "''",
	}
	for in, want := range cases {
		if got := shellQuote(in); got != want {
			t.Errorf("shellQuote(%q) = %s; want %s", in, got, want)
		}
	}
}

func TestFormatBytes(t *testing.T) {
	if got := formatBytes([]byte("a \"b\"\n\xe4\xbd")); got != `b"a \"b\"\n\xe4\xbd"` {
		t.Errorf("formatBytes = %s", got)
	}
}

func TestSyntheticVocab(t *testing.T) {
	initRandom(t)
	for range 50 {
		sv := newSyntheticVocab(syntheticVocabOptions{words: 6, spaced: 2, splitLengths: []int{2, 3, 4}, rankGaps: true, shuffleLines: true})
		maxRank, seen := -1, map[string]bool{}
		for _, tok := range sv.Vocab.Tokens {
			if tok.Rank > maxRank {
				maxRank = tok.Rank
			}
			if seen[string(tok.Bytes)] {
				t.Fatalf("duplicate token %q", tok.Bytes)
			}
			seen[string(tok.Bytes)] = true
		}
		if sv.Vocab.NVocab() != maxRank+1 {
			t.Fatalf("NVocab = %d, want %d", sv.Vocab.NVocab(), maxRank+1)
		}
		if sv.Vocab.Tokens[len(sv.Vocab.Tokens)-1].Rank == maxRank {
			t.Fatalf("shuffleLines left the highest rank on the last line")
		}
		for n, sc := range sv.Splits {
			if len(sc.Char) != n || !bytes.Equal(append(append([]byte{}, sc.Head...), sc.Tail...), []byte(sc.Char)) {
				t.Fatalf("bad split of %q: %q %q", sc.Char, sc.Head, sc.Tail)
			}
			if tiktoken.IsValidUTF8(sc.Head) || tiktoken.IsValidUTF8(sc.Tail) {
				t.Fatalf("split of %q leaves a valid half", sc.Char)
			}
		}
		parsed, err := tiktoken.ParseTiktokenFile(sv.Vocab.Serialize())
		if err != nil || !reflect.DeepEqual(parsed.Tokens, sv.Vocab.Tokens) {
			t.Fatalf("vocabulary doesn't round-trip through the file format: %v", err)
		}
	}
}

func TestMergeVocabularyShufflesBytes(t *testing.T) {
	initRandom(t)
	v := mergeVocabulary([]string{"ab"})
	if len(v.Tokens) != 257 || v.MustRank([]byte("ab")) != 256 {
		t.Fatalf("unexpected vocabulary")
	}
	for _, c := range "abcdefghijklmnopqrstuvwxyz" {
		if v.MustRank([]byte(string(c))) == int(c) {
			t.Errorf("rank of %q is its byte value", c)
		}
	}
}

func TestTrain(t *testing.T) {
	initRandom(t)
	order := shuffledBytes()
	v := tiktoken.Train([]string{"lemon", "lemon", "melon", "lemma"}, order, 10)
	ranks := map[string]int{}
	for _, tok := range v.Tokens {
		if _, dup := ranks[string(tok.Bytes)]; dup {
			t.Fatalf("duplicate token %q", tok.Bytes)
		}
		ranks[string(tok.Bytes)] = tok.Rank
	}
	if _, ok := ranks["lemon"]; !ok {
		t.Errorf("expected training to learn %q, got %d tokens", "lemon", len(v.Tokens))
	}
	// Every learned token joins two tokens of lower rank.
	for _, tok := range v.Tokens[256:] {
		found := false
		for i := 1; i < len(tok.Bytes); i++ {
			l, lok := ranks[string(tok.Bytes[:i])]
			r, rok := ranks[string(tok.Bytes[i:])]
			if lok && rok && l < tok.Rank && r < tok.Rank {
				found = true
			}
		}
		if !found {
			t.Errorf("token %q isn't a merge of two earlier tokens", tok.Bytes)
		}
	}
	if got := v.EncodeSinglePiece([]byte("lemon")); len(got) != 1 {
		t.Errorf("lemon should encode to one token, got %v", got)
	}
}

func TestTextGenerators(t *testing.T) {
	initRandom(t)
	for range 20 {
		if s := randomAccentedText(); !strings.Contains(s, "naïve") && !strings.Contains(s, "fiancée") {
			t.Errorf("accented text %q has neither naïve nor fiancée", s)
		}
		if s := randomSpacedText(); !strings.HasSuffix(s, "  ") || !strings.Contains(s, "  ") {
			t.Errorf("spaced text %q needs runs of spaces", s)
		}
		if s := randomPunctuatedSentence(true, 8); !strings.ContainsAny(s, "0123456789") || !strings.Contains(s, "'") {
			t.Errorf("sentence %q needs digits and a contraction", s)
		}
	}
}
