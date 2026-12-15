package internal

import (
	"fmt"
	"strings"

	"github.com/codecrafters-io/tester-utils/random"
)

var sentenceWords = []string{"dog", "cat", "pay", "book", "train", "river", "table", "light", "paper", "music", "garden", "window", "coffee", "market"}
var pronouns = []string{"I", "you", "we", "they", "she", "he"}
var contractions = []string{"'ll", "'ve", "'re", "'d", "'m", "'s", "'t"}
var accentedWords = []string{"naïve", "fiancée", "café", "über", "déjà", "señor", "façade", "résumé", "jalapeño", "Zürich"}

func capitalize(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

// randomPunctuatedSentence mixes words, contractions, numbers and punctuation,
// like "Dog. I'll pay 300!".
func randomPunctuatedSentence(upperContractions bool, numberDigits int) string {
	contraction := random.RandomElementFromArray(contractions)
	pronoun := random.RandomElementFromArray(pronouns)
	if upperContractions {
		contraction = strings.ToUpper(contraction)
		pronoun = strings.ToUpper(pronoun)
	}
	number := fmt.Sprint(random.RandomInt(1, 10))
	for len(number) < numberDigits {
		number += fmt.Sprint(random.RandomInt(0, 10))
	}
	words := random.RandomElementsFromArray(sentenceWords, 3)
	return fmt.Sprintf("%s%s %s%s %s %s %s%s %s",
		capitalize(words[0]), random.RandomElementFromArray([]string{".", ",", ":", ";"}),
		pronoun, contraction, words[1], number,
		words[2], random.RandomElementFromArray([]string{"!", "?", "...", "!?"}),
		capitalize(random.RandomElementFromArray(pronouns))+random.RandomElementFromArray(contractions))
}

// randomSpacedText has runs of spaces before words and at the end.
func randomSpacedText() string {
	words := random.RandomElementsFromArray(sentenceWords, 4)
	var sb strings.Builder
	for i, w := range words {
		if i > 0 {
			sb.WriteString(strings.Repeat(" ", random.RandomInt(2, 5)))
		}
		sb.WriteString(w)
	}
	sb.WriteString(strings.Repeat(" ", random.RandomInt(2, 4)))
	return sb.String()
}

func randomAccentedText() string {
	// naïve and fiancée split differently when letters are matched with [a-zA-Z].
	words := append(random.RandomElementsFromArray(accentedWords[2:], 3), random.RandomElementFromArray([]string{"naïve", "fiancée"}))
	return strings.Join(random.ShuffleArray(words), " ")
}

// randomMixedWhitespaceText joins words with newlines, spaces and tabs.
func randomMixedWhitespaceText() string {
	separators := random.ShuffleArray([]string{"\n", "\n\n", "  \n", "\n  ", " \n\n ", "\t", "\r\n"})
	words := random.RandomElementsFromArray(sentenceWords, 5)
	var sb strings.Builder
	for i, w := range words {
		if i > 0 {
			sb.WriteString(separators[i-1])
		}
		sb.WriteString(w)
	}
	sb.WriteString(random.RandomElementFromArray([]string{"\n  \n", " \n", "\n\n"}))
	return sb.String()
}
