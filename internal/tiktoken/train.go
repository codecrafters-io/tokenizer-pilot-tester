package tiktoken

import "bytes"

// Train learns merges from words the way a simple BPE trainer does: start from
// the given order of the 256 single bytes, then repeatedly add the most
// frequent adjacent pair as the next rank (ties go to the smallest bytes),
// until numMerges are added or no pair appears twice.
func Train(words []string, byteOrder []byte, numMerges int) *Vocabulary {
	tokens := []Token{}
	for rank, b := range byteOrder {
		tokens = append(tokens, Token{Bytes: []byte{b}, Rank: rank})
	}
	split := [][][]byte{}
	for _, w := range words {
		parts := [][]byte{}
		for i := range len(w) {
			parts = append(parts, []byte(w[i:i+1]))
		}
		split = append(split, parts)
	}
	for range numMerges {
		counts := map[string]int{}
		firstLen := map[string]int{}
		for _, parts := range split {
			for i := 0; i+1 < len(parts); i++ {
				key := string(parts[i]) + "\x00" + string(parts[i+1])
				counts[key]++
				firstLen[key] = len(parts[i])
			}
		}
		best, bestCount := "", 1
		for key, c := range counts {
			if c > bestCount || (c == bestCount && c > 1 && key < best) {
				best, bestCount = key, c
			}
		}
		if best == "" {
			break
		}
		left := []byte(best[:firstLen[best]])
		right := []byte(best[firstLen[best]+1:])
		merged := append(append([]byte{}, left...), right...)
		tokens = append(tokens, Token{Bytes: merged, Rank: len(tokens)})
		for wi, parts := range split {
			out := [][]byte{}
			for i := 0; i < len(parts); i++ {
				if i+1 < len(parts) && bytes.Equal(parts[i], left) && bytes.Equal(parts[i+1], right) {
					out = append(out, merged)
					i++
				} else {
					out = append(out, parts[i])
				}
			}
			split[wi] = out
		}
	}
	return NewVocabulary(tokens)
}
