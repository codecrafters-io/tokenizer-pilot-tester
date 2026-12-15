package internal

import (
	"github.com/codecrafters-io/tester-utils/test_case_harness"
	"github.com/codecrafters-io/tokenizer-pilot-tester/internal/tiktoken"
)

// Split text with the GPT-4 pattern
func testSplitTextWithTheGPT4Pattern(harness *test_case_harness.TestCaseHarness) error {
	r, err := newTokenizerRunner(harness)
	if err != nil {
		return err
	}
	enc := tiktoken.Cl100kBase()
	if err := r.writeEncodingFile(enc); err != nil {
		return err
	}
	cases := []struct{ name, text string }{
		{"two words", "hello world"},
		// Catches using GPT-2's pattern: digits must be split in groups of three, and contractions match in any case.
		{"long numbers and capitalized contractions", randomPunctuatedSentence(true, random7to10())},
		// Catches merging newlines with the spaces around them.
		{"a newline, spaces and a newline at the end", "today\n  \n"},
		{"words separated by mixed newlines and spaces", randomMixedWhitespaceText()},
	}
	for _, c := range cases {
		r.startCase(c.name)
		if err := r.expectEncodeOrdinary(enc, c.text); err != nil {
			return err
		}
	}
	return nil
}
