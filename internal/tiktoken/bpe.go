package tiktoken

// BytePairMerge splits piece into parts the way tiktoken's byte_pair_merge
// does: start from single bytes, repeatedly merge the adjacent pair whose
// joined bytes have the lowest rank (leftmost on ties), and stop when no
// adjacent pair is a token.
func (v *Vocabulary) BytePairMerge(piece []byte) [][]byte {
	parts := make([][]byte, len(piece))
	for i := range piece {
		parts[i] = piece[i : i+1]
	}
	for {
		best, bestRank := -1, 0
		for i := 0; i+1 < len(parts); i++ {
			joined := piece[offset(piece, parts[i]) : offset(piece, parts[i+1])+len(parts[i+1])]
			if r, ok := v.ranks[string(joined)]; ok && (best == -1 || r < bestRank) {
				best, bestRank = i, r
			}
		}
		if best == -1 {
			return parts
		}
		start := offset(piece, parts[best])
		merged := piece[start : start+len(parts[best])+len(parts[best+1])]
		parts = append(parts[:best], append([][]byte{merged}, parts[best+2:]...)...)
	}
}

func offset(piece []byte, part []byte) int {
	return cap(piece) - cap(part)
}

// EncodeSinglePiece is tiktoken's _encode_single_piece: a piece that is a token
// is returned as that token, otherwise its bytes are merged with BPE.
func (v *Vocabulary) EncodeSinglePiece(piece []byte) []int {
	if r, ok := v.ranks[string(piece)]; ok {
		return []int{r}
	}
	ids := []int{}
	for _, part := range v.BytePairMerge(piece) {
		ids = append(ids, v.MustRank(part))
	}
	return ids
}
