package internal

import (
	"fmt"

	"github.com/codecrafters-io/tester-utils/test_case_harness"
)

// Load a vocabulary
func testLoadAVocabulary(harness *test_case_harness.TestCaseHarness) error {
	r, err := newTokenizerRunner(harness)
	if err != nil {
		return err
	}

	cases := []struct {
		name string
		opts syntheticVocabOptions
	}{
		{"ranks 0 to N-1", syntheticVocabOptions{words: 5}},
		// Catches counting lines instead of reading ranks.
		{"ranks that skip numbers", syntheticVocabOptions{words: 6, rankGaps: true}},
		// Catches taking the last line's rank instead of the highest.
		{"highest rank not on the last line", syntheticVocabOptions{words: 6, rankGaps: true, shuffleLines: true}},
	}
	for _, c := range cases {
		r.startCase(c.name)
		sv := newSyntheticVocab(c.opts)
		if err := r.writeVocabulary(sv.Name, sv.Vocab); err != nil {
			return err
		}
		expected := sv.Vocab.NVocab()
		result, err := r.run(sv.Name, "n_vocab")
		if err != nil {
			return err
		}
		if err := assertExitedCleanly(result); err != nil {
			return err
		}
		actual, err := parseIds(result.Stdout)
		if err != nil || len(actual) != 1 {
			return fmt.Errorf("Expected %q on stdout, got %q", fmt.Sprintf("%d\n", expected), string(result.Stdout))
		}
		if actual[0] != expected {
			return fmt.Errorf("Expected n_vocab %d, got %d.\nn_vocab is the highest rank plus one: the file has %d lines and its highest rank is %d", expected, actual[0], len(sv.Vocab.Tokens), expected-1)
		}
		r.logger.Successf("✓ n_vocab is %d", expected)
	}
	return nil
}
