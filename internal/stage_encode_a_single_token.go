package internal

import (
	"strconv"

	"github.com/codecrafters-io/tester-utils/random"
	"github.com/codecrafters-io/tester-utils/test_case_harness"
)

func itoa(i int) string { return strconv.Itoa(i) }

// Encode a single token
func testEncodeASingleToken(harness *test_case_harness.TestCaseHarness) error {
	r, err := newTokenizerRunner(harness)
	if err != nil {
		return err
	}
	sv := newSyntheticVocab(syntheticVocabOptions{words: 3, spaced: 2, rankGaps: true})
	if err := r.writeVocabulary(sv.Name, sv.Vocab); err != nil {
		return err
	}
	words := random.ShuffleArray(sv.Words)
	describe := describeVocabToken(sv.Vocab)

	for _, c := range []struct{ name, text string }{
		{"a word token", words[0]},
		// Catches stripping or splitting the argument.
		{"a token with a leading space", random.RandomElementFromArray(sv.Spaced)},
	} {
		r.startCase(c.name)
		result, err := r.run(sv.Name, "encode_single_token", c.text)
		if err != nil {
			return err
		}
		if err := assertIds(result, []int{sv.id(c.text)}, describe); err != nil {
			return err
		}
		r.logger.Successf("✓ %q is token %d", c.text, sv.id(c.text))
	}

	// Catches encoding the text instead of looking it up, or printing nothing with exit code 0.
	r.startCase("text that is two tokens joined together")
	text := words[1] + words[2]
	result, err := r.run(sv.Name, "encode_single_token", text)
	if err != nil {
		return err
	}
	if err := assertFailure(result, "", strconv.Quote(text)+" is not a single token (tiktoken raises KeyError)"); err != nil {
		return err
	}
	r.logger.Successf("✓ Exited with code %d and an error", result.ExitCode)
	return nil
}
