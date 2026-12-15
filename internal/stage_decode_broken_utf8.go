package internal

import (
	"strings"

	"github.com/codecrafters-io/tester-utils/random"
	"github.com/codecrafters-io/tester-utils/test_case_harness"
	"github.com/codecrafters-io/tokenizer-pilot-tester/internal/tiktoken"
)

func decodeExpected(sv *syntheticVocab, ids []int) string {
	return tiktoken.DecodeReplace(sv.Vocab.DecodeBytes(ids))
}

// Decode broken UTF-8
func testDecodeBrokenUTF8(harness *test_case_harness.TestCaseHarness) error {
	r, err := newTokenizerRunner(harness)
	if err != nil {
		return err
	}
	sv := newSyntheticVocab(syntheticVocabOptions{words: 3, spaced: 3, splitLengths: []int{2, 3, 4}})
	if err := r.writeVocabulary(sv.Name, sv.Vocab); err != nil {
		return err
	}
	two, three, four := sv.Splits[2], sv.Splits[3], sv.Splits[4]
	words, spaced := random.ShuffleArray(sv.Words), random.ShuffleArray(sv.Spaced)

	// A random mix of tokens that is sure to hold broken UTF-8.
	mix := [][]byte{}
	for !strings.ContainsRune(tiktoken.DecodeReplace(joinBytes(mix)), '�') || len(mix) < 6 {
		mix = append(mix, random.RandomElementFromArray(sv.Vocab.Tokens).Bytes)
	}

	cases := []struct {
		name   string
		tokens [][]byte
	}{
		// Catches crashing on, or dropping, a cut-off character at the end.
		{"text that ends partway through a 3-byte character", [][]byte{[]byte(words[0]), []byte(spaced[0]), three.Head}},
		// Catches replacing more than the stray byte.
		{"a stray continuation byte between two words", [][]byte{[]byte(words[1]), two.Tail, []byte(spaced[1])}},
		// Catches one replacement per byte, or one for the whole invalid run.
		{"two incomplete sequences in a row", [][]byte{[]byte(words[2]), three.Head, four.Head, []byte(spaced[2])}},
		{"a random mix of whole and cut characters", mix},
	}
	for _, c := range cases {
		r.startCase(c.name)
		if err := r.expectDecode(sv, c.tokens); err != nil {
			return err
		}
	}
	return nil
}

func joinBytes(parts [][]byte) []byte {
	out := []byte{}
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}
