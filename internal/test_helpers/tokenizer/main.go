// Command tokenizer is the program the tester's own tests run: a command-line
// tiktoken built on the tester's Go port, which is checked against answers
// recorded from tiktoken. Setting TOKENIZER_BUG makes it repeat a mistake a
// learner could make, so the tests can record what the tester says about it.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/codecrafters-io/tokenizer-pilot-tester/internal/tiktoken"
)

var bug = os.Getenv("TOKENIZER_BUG")

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

func printIds(ids []int) {
	parts := []string{}
	for _, id := range ids {
		parts = append(parts, strconv.Itoa(id))
	}
	fmt.Println(strings.Join(parts, " "))
}

func main() {
	if len(os.Args) < 3 {
		fail("usage: your_program.sh <encoding> <command> [args]")
	}
	name, command, args := os.Args[1], os.Args[2], os.Args[3:]
	contents, err := os.ReadFile(name + ".tiktoken")
	if err != nil {
		fail("%v", err)
	}
	vocab, err := tiktoken.ParseTiktokenFile(contents)
	if err != nil {
		fail("%v", err)
	}
	enc := &tiktoken.Encoding{Name: name, Vocab: vocab, SpecialTokens: map[string]int{}}
	switch name {
	case "r50k_base":
		enc.Split, enc.SpecialTokens = tiktoken.SplitR50k, tiktoken.R50kBase().SpecialTokens
	case "cl100k_base":
		enc.Split, enc.SpecialTokens = tiktoken.SplitCl100k, tiktoken.Cl100kBase().SpecialTokens
		if bug == "gpt2_pattern_for_cl100k" {
			enc.Split = tiktoken.SplitR50k
		}
	}
	if bug == "no_lookahead" && enc.Split != nil {
		split := enc.Split
		enc.Split = func(s string) []string {
			pieces := split(s)
			for i := 0; i+1 < len(pieces); i++ {
				if strings.TrimSpace(pieces[i]) == "" && strings.HasPrefix(pieces[i+1], " ") && strings.TrimSpace(pieces[i+1]) != "" {
					pieces[i] += " "
					pieces[i+1] = pieces[i+1][1:]
				}
			}
			return pieces
		}
	}
	if bug == "no_pretokenization" {
		enc.Split = func(s string) []string { return []string{s} }
	}
	if bug == "ascii_letters_only" && enc.Split != nil {
		split := enc.Split
		enc.Split = func(s string) []string {
			out := []string{}
			for _, p := range split(s) {
				start := 0
				for i, c := range p {
					if i > start && (c > unicode.MaxASCII) != (rune(p[start]) > unicode.MaxASCII) {
						out = append(out, p[start:i])
						start = i
					}
				}
				out = append(out, p[start:])
			}
			return out
		}
	}

	ids := func() []int {
		out := []int{}
		for _, a := range args {
			id, err := strconv.Atoi(a)
			if err != nil {
				fail("not a token id: %s", a)
			}
			out = append(out, id)
		}
		return out
	}

	switch command {
	case "n_vocab":
		if bug == "count_lines" {
			printIds([]int{len(vocab.Tokens)})
			return
		}
		printIds([]int{vocab.NVocab()})
	case "decode_single_token_bytes":
		b, ok := vocab.TokenBytes(ids()[0])
		if !ok {
			fail("KeyError: %s", args[0])
		}
		if bug == "trailing_newline" {
			b = append(b, '\n')
		}
		os.Stdout.Write(b)
	case "decode":
		b := enc.DecodeBytes(ids())
		text := tiktoken.DecodeReplace(b)
		switch bug {
		case "strict_decode":
			if !tiktoken.IsValidUTF8(b) {
				fail("UnicodeDecodeError")
			}
		case "decode_each_token":
			text = ""
			for _, id := range ids() {
				t, _ := vocab.TokenBytes(id)
				text += tiktoken.DecodeReplace(t)
			}
		case "replace_per_run":
			text = strings.ToValidUTF8(string(b), "\uFFFD")
		case "replace_per_byte":
			text = string(b)
			var sb strings.Builder
			for _, r := range text {
				sb.WriteRune(r)
			}
			text = sb.String()
		}
		os.Stdout.WriteString(text)
	case "encode_single_token":
		if r, ok := vocab.Rank([]byte(args[0])); ok {
			printIds([]int{r})
			return
		}
		if bug == "print_none" {
			fmt.Println("None")
			return
		}
		fail("KeyError: %q", args[0])
	case "_encode_single_piece":
		printIds(encodeSinglePiece(vocab, []byte(args[0])))
	case "encode_ordinary":
		printIds(encodeOrdinary(enc, args[0]))
	case "encode":
		allowed, disallowAll := map[string]bool{}, true
		for _, flag := range args[1:] {
			switch {
			case flag == "--allowed_special=all":
				allowed = enc.AllSpecial()
			case strings.HasPrefix(flag, "--allowed_special="):
				for _, tok := range strings.Split(strings.TrimPrefix(flag, "--allowed_special="), ",") {
					allowed[tok] = true
				}
			case flag == "--disallowed_special=":
				disallowAll = false
			}
		}
		if bug == "allow_all_when_any_allowed" && len(allowed) > 0 {
			allowed = enc.AllSpecial()
		}
		if bug == "no_disallowed_check" {
			disallowAll = false
		}
		if bug == "special_tokens_as_text" {
			printIds(encodeOrdinary(enc, args[0]))
			return
		}
		ids, err := enc.Encode(args[0], allowed, disallowAll)
		if err != nil {
			fail("ValueError: %v", err)
		}
		printIds(ids)
	default:
		fail("unknown command: %s", command)
	}
}

func encodeOrdinary(enc *tiktoken.Encoding, text string) []int {
	out := []int{}
	for _, piece := range enc.Split(text) {
		out = append(out, encodeSinglePiece(enc.Vocab, []byte(piece))...)
	}
	return out
}

func encodeSinglePiece(vocab *tiktoken.Vocabulary, piece []byte) []int {
	switch bug {
	case "longest_match":
		out := []int{}
		for len(piece) > 0 {
			for n := len(piece); n > 0; n-- {
				if r, ok := vocab.Rank(piece[:n]); ok {
					out = append(out, r)
					piece = piece[n:]
					break
				}
			}
		}
		return out
	case "no_whole_token_shortcut":
		out := []int{}
		for _, p := range vocab.BytePairMerge(piece) {
			out = append(out, vocab.MustRank(p))
		}
		return out
	case "byte_values_as_ranks":
		if r, ok := vocab.Rank(piece); ok {
			return []int{r}
		}
		out := []int{}
		for _, p := range vocab.BytePairMerge(piece) {
			if len(p) == 1 {
				out = append(out, int(p[0]))
			} else {
				out = append(out, vocab.MustRank(p))
			}
		}
		return out
	case "rightmost_tie", "merge_once":
		if r, ok := vocab.Rank(piece); ok {
			return []int{r}
		}
		parts := [][]byte{}
		for i := range piece {
			parts = append(parts, piece[i:i+1])
		}
		for round := 0; ; round++ {
			best, bestRank := -1, 0
			for i := 0; i+1 < len(parts); i++ {
				joined := append(append([]byte{}, parts[i]...), parts[i+1]...)
				if r, ok := vocab.Rank(joined); ok && (best == -1 || r < bestRank || (bug == "rightmost_tie" && r == bestRank)) {
					best, bestRank = i, r
				}
			}
			if best == -1 || (bug == "merge_once" && round == 1) {
				break
			}
			merged := append(append([]byte{}, parts[best]...), parts[best+1]...)
			parts = append(parts[:best], append([][]byte{merged}, parts[best+2:]...)...)
		}
		out := []int{}
		for _, p := range parts {
			out = append(out, vocab.MustRank(p))
		}
		return out
	}
	return vocab.EncodeSinglePiece(piece)
}
