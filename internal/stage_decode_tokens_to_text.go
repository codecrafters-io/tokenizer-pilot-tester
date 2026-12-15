package internal

import (
	"github.com/codecrafters-io/tester-utils/random"
	"github.com/codecrafters-io/tester-utils/test_case_harness"
)

// Decode tokens to text
func testDecodeTokensToText(harness *test_case_harness.TestCaseHarness) error {
	r, err := newTokenizerRunner(harness)
	if err != nil {
		return err
	}
	sv := newSyntheticVocab(syntheticVocabOptions{words: 3, spaced: 3, splitLengths: []int{2, 3}, rankGaps: true})
	if err := r.writeVocabulary(sv.Name, sv.Vocab); err != nil {
		return err
	}
	two, three := sv.Splits[2], sv.Splits[3]
	spaced := random.ShuffleArray(sv.Spaced)

	cases := []struct {
		name   string
		tokens [][]byte
	}{
		// Catches decoding only the first id, or joining tokens with separators.
		{"ASCII words", [][]byte{[]byte(sv.Words[0]), []byte(spaced[0]), []byte(spaced[1])}},
		// Catches decoding each token to text on its own before joining.
		{"characters split across two tokens", [][]byte{
			[]byte(sv.Words[1]), two.Head, two.Tail, []byte(spaced[2]), three.Head, three.Tail,
		}},
	}
	for _, c := range cases {
		r.startCase(c.name)
		if err := r.expectDecode(sv, c.tokens); err != nil {
			return err
		}
	}
	return nil
}

// expectDecode runs decode on the ids of tokens and expects tiktoken's text.
func (r *tokenizerRunner) expectDecode(sv *syntheticVocab, tokens [][]byte) error {
	args := []string{sv.Name, "decode"}
	ids := []int{}
	for _, t := range tokens {
		ids = append(ids, sv.idOf(t))
		args = append(args, itoa(sv.idOf(t)))
	}
	expected := []byte(decodeExpected(sv, ids))
	result, err := r.run(args...)
	if err != nil {
		return err
	}
	if err := assertRawBytes(r.logger, result, expected); err != nil {
		return err
	}
	r.logger.Successf("✓ Decoded to %q", string(expected))
	return nil
}
