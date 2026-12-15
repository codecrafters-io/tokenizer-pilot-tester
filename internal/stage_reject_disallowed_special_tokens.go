package internal

import (
	"fmt"

	"github.com/codecrafters-io/tester-utils/random"
	"github.com/codecrafters-io/tester-utils/test_case_harness"
	"github.com/codecrafters-io/tokenizer-pilot-tester/internal/tiktoken"
)

// Reject disallowed special tokens
func testRejectDisallowedSpecialTokens(harness *test_case_harness.TestCaseHarness) error {
	r, err := newTokenizerRunner(harness)
	if err != nil {
		return err
	}
	enc := tiktoken.Cl100kBase()
	if err := r.writeEncodingFile(enc); err != nil {
		return err
	}
	words := random.RandomElementsFromArray(sentenceWords, 4)

	// Catches encoding special token text when no flag allows it.
	r.startCase("<|endoftext|> with no flags")
	if err := r.expectDisallowed(enc, "<|endoftext|>", enc.Name, "encode", "hi <|endoftext|>"); err != nil {
		return err
	}

	// Catches allowing every special token once any is allowed.
	r.startCase("<|endoftext|> when only <|fim_prefix|> is allowed")
	text := fmt.Sprintf("%s <|fim_prefix|> %s <|endoftext|>", words[0], words[1])
	if err := r.expectDisallowed(enc, "<|endoftext|>", enc.Name, "encode", text, "--allowed_special=<|fim_prefix|>"); err != nil {
		return err
	}

	// Catches ignoring the allowed list.
	r.startCase("<|fim_prefix|> when only <|fim_prefix|> is allowed")
	text = fmt.Sprintf("%s<|fim_prefix|> %s", words[2], words[3])
	expected, _ := enc.Encode(text, map[string]bool{"<|fim_prefix|>": true}, true)
	if err := r.expectEncoding(enc, expected, enc.Name, "encode", text, "--allowed_special=<|fim_prefix|>"); err != nil {
		return err
	}

	// Catches rejecting even when the check is turned off, or dropping the special token text.
	r.startCase("<|endoftext|> with the check turned off")
	text = fmt.Sprintf("%s <|endoftext|>", words[0])
	return r.expectEncoding(enc, enc.EncodeOrdinary(text), enc.Name, "encode", text, "--disallowed_special=")
}

func (r *tokenizerRunner) expectDisallowed(enc *tiktoken.Encoding, token string, args ...string) error {
	result, err := r.run(args...)
	if err != nil {
		return err
	}
	message := tiktoken.DisallowedSpecialError{Token: token}.Error()
	message = message[:len(message)-1] // tiktoken's message goes on after the token
	if err := assertFailure(result, message, token+" isn't allowed"); err != nil {
		return err
	}
	r.logger.Successf("✓ Exited with code %d and the disallowed special token error", result.ExitCode)
	return nil
}
