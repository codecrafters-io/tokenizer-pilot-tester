package internal

import (
	"strings"

	"github.com/codecrafters-io/tester-utils/random"
	"github.com/codecrafters-io/tester-utils/test_case_harness"
	"github.com/codecrafters-io/tokenizer-pilot-tester/internal/tiktoken"
)

// Merge bytes with BPE
func testMergeBytesWithBPE(harness *test_case_harness.TestCaseHarness) error {
	r, err := newTokenizerRunner(harness)
	if err != nil {
		return err
	}

	// x, y, z, w and the letters of the whole-piece token are all different.
	letters := randomLetters(9, "")
	x, y, z, w := letters[0:1], letters[1:2], letters[2:3], letters[3:4]
	whole := letters[4:9]
	name := randomVocabName()
	vocab := mergeVocabulary([]string{y + z, x + y, w + w, whole})
	if err := r.writeVocabularySummary(name, vocab); err != nil {
		return err
	}

	cases := []struct {
		name  string
		piece string
	}{
		// Catches longest-match or left-to-right merging: the lower-ranked yz wins over xy.
		{"the pair with the lowest rank merges first", x + y + z},
		// Catches picking the rightmost pair on ties.
		{"ties go to the leftmost pair", w + w + w},
		// Catches skipping tiktoken's shortcut for a piece that is a token itself.
		{"a piece that is itself a token", whole},
	}
	for _, c := range cases {
		r.startCase(c.name)
		if err := r.expectSinglePiece(name, vocab, c.piece); err != nil {
			return err
		}
	}

	// Catches merging only once, stopping early, or using byte values as ranks.
	r.startCase("words against a trained vocabulary")
	trainingWords := random.RandomElementsFromArray(vocabWords, 5)
	corpus := []string{}
	for range 30 {
		corpus = append(corpus, random.RandomElementFromArray(trainingWords))
	}
	trained := tiktoken.Train(corpus, shuffledBytes(), 30)
	trainedName := randomVocabName() + "_trained"
	r.logger.Infof("Training a vocabulary on: %s", strings.Join(corpus, " "))
	if err := r.writeVocabularySummary(trainedName, trained); err != nil {
		return err
	}
	// Words from the corpus need several merges each, so stopping early shows.
	first, second := random.RandomElementFromArray(corpus), random.RandomElementFromArray(corpus)
	pieces := []string{
		first + second,
		second + randomLetters(2, ""),
		strings.Repeat(first[:2], 3),
	}
	for _, piece := range pieces {
		if err := r.expectSinglePiece(trainedName, trained, piece); err != nil {
			return err
		}
	}
	return nil
}

func (r *tokenizerRunner) expectSinglePiece(name string, vocab *tiktoken.Vocabulary, piece string) error {
	expected := vocab.EncodeSinglePiece([]byte(piece))
	result, err := r.run(name, "_encode_single_piece", piece)
	if err != nil {
		return err
	}
	if err := assertIds(result, expected, describeVocabToken(vocab)); err != nil {
		return err
	}
	parts := []string{}
	for _, id := range expected {
		b, _ := vocab.TokenBytes(id)
		parts = append(parts, formatBytes(b))
	}
	r.logger.Successf("✓ %s (%s)", idsString(expected), strings.Join(parts, " "))
	return nil
}
