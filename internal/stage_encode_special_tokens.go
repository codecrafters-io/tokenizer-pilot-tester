package internal

import (
	"fmt"

	"github.com/codecrafters-io/tester-utils/random"
	"github.com/codecrafters-io/tester-utils/test_case_harness"
	"github.com/codecrafters-io/tokenizer-pilot-tester/internal/tiktoken"
)

func random7to10() int { return random.RandomInt(7, 11) }

// Encode special tokens
func testEncodeSpecialTokens(harness *test_case_harness.TestCaseHarness) error {
	r, err := newTokenizerRunner(harness)
	if err != nil {
		return err
	}
	enc := tiktoken.Cl100kBase()
	if err := r.writeEncodingFile(enc); err != nil {
		return err
	}
	words := random.RandomElementsFromArray(sentenceWords, 4)
	cases := []struct{ name, text string }{
		// Catches encoding special token text as ordinary text.
		{"text ending in <|endoftext|>", "hello <|endoftext|>"},
		// Catches splitting the whole text with the pattern, so pieces run into the special tokens.
		{"<|fim_prefix|> and <|fim_middle|> between words", fmt.Sprintf("%s  <|fim_prefix|>%s %s<|fim_middle|> %s!", words[0], words[1], words[2], words[3])},
	}
	for _, c := range cases {
		r.startCase(c.name)
		expected, err := enc.Encode(c.text, enc.AllSpecial(), false)
		if err != nil {
			return err
		}
		if err := r.expectEncoding(enc, expected, enc.Name, "encode", c.text, "--allowed_special=all"); err != nil {
			return err
		}
	}
	return nil
}
