package internal

import (
	"github.com/codecrafters-io/tester-utils/random"
	"github.com/codecrafters-io/tester-utils/test_case_harness"
)

// Decode a single token
func testDecodeASingleToken(harness *test_case_harness.TestCaseHarness) error {
	r, err := newTokenizerRunner(harness)
	if err != nil {
		return err
	}
	sv := newSyntheticVocab(syntheticVocabOptions{words: 3, spaced: 2, splitLengths: []int{3}, rankGaps: true})
	if err := r.writeVocabulary(sv.Name, sv.Vocab); err != nil {
		return err
	}

	cases := []struct {
		name  string
		token []byte
	}{
		// Catches printing anything after the bytes, such as a newline.
		{"a word token", []byte(random.RandomElementFromArray(sv.Words))},
		// Catches stripping whitespace from the token.
		{"a token with a leading space", []byte(random.RandomElementFromArray(sv.Spaced))},
		// Catches decoding the bytes as text before writing them.
		{"a token that isn't valid UTF-8 on its own", sv.Splits[3].Head},
	}
	for _, c := range cases {
		r.startCase(c.name)
		id := sv.idOf(c.token)
		result, err := r.run(sv.Name, "decode_single_token_bytes", itoa(id))
		if err != nil {
			return err
		}
		if err := assertRawBytes(r.logger, result, c.token); err != nil {
			return err
		}
		r.logger.Successf("✓ Token %d is %s", id, formatBytes(c.token))
	}
	return nil
}
