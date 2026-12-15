package tiktoken

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// answers.json is recorded from tiktoken and CPython by testdata/record_answers.py.
type answers struct {
	EncodeOrdinary []struct {
		Encoding string `json:"encoding"`
		Text     string `json:"text"`
		Ids      []int  `json:"ids"`
	} `json:"encode_ordinary"`
	Encode []struct {
		Encoding    string          `json:"encoding"`
		Text        string          `json:"text"`
		Allowed     json.RawMessage `json:"allowed"`
		DisallowAll bool            `json:"disallow_all"`
		Ids         []int           `json:"ids"`
		Error       string          `json:"error"`
	} `json:"encode"`
	SinglePiece []struct {
		Encoding string `json:"encoding"`
		Piece    string `json:"piece"`
		Ids      []int  `json:"ids"`
	} `json:"single_piece"`
	CustomVocabs []struct {
		Tokens [][]int `json:"tokens"`
		Pieces []struct {
			Piece string `json:"piece"`
			Ids   []int  `json:"ids"`
		} `json:"pieces"`
	} `json:"custom_vocabs"`
	DecodeReplace []struct {
		Bytes []int  `json:"bytes"`
		Text  string `json:"text"`
	} `json:"decode_replace"`
}

func loadAnswers(t *testing.T) answers {
	t.Helper()
	data, err := os.ReadFile("testdata/answers.json")
	if err != nil {
		t.Fatal(err)
	}
	var a answers
	if err := json.Unmarshal(data, &a); err != nil {
		t.Fatal(err)
	}
	return a
}

func encodingByName(name string) *Encoding {
	if name == "r50k_base" {
		return R50kBase()
	}
	return Cl100kBase()
}

func toBytes(ints []int) []byte {
	b := make([]byte, len(ints))
	for i, v := range ints {
		b[i] = byte(v)
	}
	return b
}

func TestEncodeOrdinaryMatchesTiktoken(t *testing.T) {
	a := loadAnswers(t)
	if len(a.EncodeOrdinary) < 6000 {
		t.Fatalf("expected at least 6000 recorded answers, got %d", len(a.EncodeOrdinary))
	}
	failures := 0
	for _, c := range a.EncodeOrdinary {
		got := encodingByName(c.Encoding).EncodeOrdinary(c.Text)
		if !reflect.DeepEqual(got, c.Ids) {
			failures++
			if failures < 10 {
				t.Errorf("%s encode_ordinary(%q): expected %v, got %v (pieces %q)", c.Encoding, c.Text, c.Ids, got, encodingByName(c.Encoding).Split(c.Text))
			}
		}
	}
}

func TestEncodeMatchesTiktoken(t *testing.T) {
	a := loadAnswers(t)
	errors := 0
	for _, c := range a.Encode {
		enc := encodingByName(c.Encoding)
		allowed := map[string]bool{}
		var all string
		if json.Unmarshal(c.Allowed, &all) == nil && all == "all" {
			allowed = enc.AllSpecial()
		} else {
			var list []string
			if err := json.Unmarshal(c.Allowed, &list); err != nil {
				t.Fatal(err)
			}
			for _, tok := range list {
				allowed[tok] = true
			}
		}
		got, err := enc.Encode(c.Text, allowed, c.DisallowAll)
		if c.Error != "" {
			errors++
			if err == nil || err.Error() != c.Error {
				t.Errorf("%s encode(%q): expected error %q, got %v", c.Encoding, c.Text, c.Error, err)
			}
			continue
		}
		if err != nil || !reflect.DeepEqual(got, c.Ids) {
			t.Errorf("%s encode(%q, allowed=%s): expected %v, got %v, %v", c.Encoding, c.Text, c.Allowed, c.Ids, got, err)
		}
	}
	if errors == 0 {
		t.Errorf("expected some recorded errors")
	}
}

func TestEncodeSinglePieceMatchesTiktoken(t *testing.T) {
	a := loadAnswers(t)
	for _, c := range a.SinglePiece {
		got := encodingByName(c.Encoding).Vocab.EncodeSinglePiece([]byte(c.Piece))
		if !reflect.DeepEqual(got, c.Ids) {
			t.Errorf("%s _encode_single_piece(%q): expected %v, got %v", c.Encoding, c.Piece, c.Ids, got)
		}
	}
	for vi, v := range a.CustomVocabs {
		tokens := []Token{}
		for rank, tok := range v.Tokens {
			tokens = append(tokens, Token{Bytes: toBytes(tok), Rank: rank})
		}
		vocab := NewVocabulary(tokens)
		for _, c := range v.Pieces {
			got := vocab.EncodeSinglePiece([]byte(c.Piece))
			if !reflect.DeepEqual(got, c.Ids) {
				t.Errorf("custom vocab %d _encode_single_piece(%q): expected %v, got %v", vi, c.Piece, c.Ids, got)
			}
		}
	}
}

func TestDecodeReplaceMatchesCPython(t *testing.T) {
	a := loadAnswers(t)
	for _, c := range a.DecodeReplace {
		b := toBytes(c.Bytes)
		if got := DecodeReplace(b); got != c.Text {
			t.Errorf("DecodeReplace(%q): expected %q, got %q", b, c.Text, got)
		}
		if IsValidUTF8(b) != (c.Text == string(b)) {
			t.Errorf("IsValidUTF8(%q) is wrong", b)
		}
	}
}

func TestKnownIds(t *testing.T) {
	cases := []struct {
		enc  *Encoding
		text string
		ids  []int
	}{
		{R50kBase(), "hello world", []int{31373, 995}},
		{Cl100kBase(), "hello world", []int{15339, 1917}},
		{Cl100kBase(), "today\n  \n", []int{31213, 14211}},
		{Cl100kBase(), "today\n \n", []int{31213, 27907}},
		{R50kBase(), "dog. I'll pay 300!", []int{9703, 13, 314, 1183, 1414, 5867, 0}},
	}
	for _, c := range cases {
		if got := c.enc.EncodeOrdinary(c.text); !reflect.DeepEqual(got, c.ids) {
			t.Errorf("%s %q: expected %v, got %v", c.enc.Name, c.text, c.ids, got)
		}
	}
	if n := R50kBase().Vocab.NVocab(); n != 50256 {
		t.Errorf("r50k_base mergeable ranks n_vocab: expected 50256, got %d", n)
	}
}
