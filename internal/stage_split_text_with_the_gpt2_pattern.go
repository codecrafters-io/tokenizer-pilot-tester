package internal

import (
	"github.com/codecrafters-io/tester-utils/test_case_harness"
	"github.com/codecrafters-io/tokenizer-pilot-tester/internal/tiktoken"
)

// Split text with the GPT-2 pattern
func testSplitTextWithTheGPT2Pattern(harness *test_case_harness.TestCaseHarness) error {
	r, err := newTokenizerRunner(harness)
	if err != nil {
		return err
	}
	enc := tiktoken.R50kBase()
	if err := r.writeEncodingFile(enc); err != nil {
		return err
	}
	cases := []struct{ name, text string }{
		{"two words", "hello world"},
		// Catches running BPE on the whole text, or a pattern that misses contractions, digits or punctuation.
		{"punctuation, contractions and digits", randomPunctuatedSentence(false, 3) + "\n\n" + randomPunctuatedSentence(false, 2)},
		// Catches \s+ without the (?!\S) lookahead.
		{"runs of spaces before words and at the end", randomSpacedText()},
		// Catches matching letters with [a-zA-Z] instead of \p{L}.
		{"letters outside ASCII", randomAccentedText()},
	}
	for _, c := range cases {
		r.startCase(c.name)
		if err := r.expectEncodeOrdinary(enc, c.text); err != nil {
			return err
		}
	}
	return nil
}

func (r *tokenizerRunner) expectEncodeOrdinary(enc *tiktoken.Encoding, text string) error {
	return r.expectEncoding(enc, enc.EncodeOrdinary(text), enc.Name, "encode_ordinary", text)
}

func (r *tokenizerRunner) expectEncoding(enc *tiktoken.Encoding, expected []int, args ...string) error {
	result, err := r.run(args...)
	if err != nil {
		return err
	}
	if err := assertIds(result, expected, describeEncodingToken(enc)); err != nil {
		return err
	}
	r.logger.Successf("✓ %s", idsString(expected))
	return nil
}
