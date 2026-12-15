#!/bin/sh
# The program every stage passes with: a command-line tiktoken built on the
# tester's Go port (internal/tiktoken), which its tests check against answers
# recorded from tiktoken. The tester's tests build it once and set
# TOKENIZER_BIN; otherwise this builds it. TOKENIZER_BUG, when set, makes it
# repeat a learner's mistake (see test_helpers/scenarios).
set -e
if [ -z "$TOKENIZER_BIN" ]; then
  TOKENIZER_BIN="${TMPDIR:-/tmp}/tokenizer-pass-all"
  (cd "$(dirname "$0")/../tokenizer" && go build -o "$TOKENIZER_BIN" .)
fi
exec "$TOKENIZER_BIN" "$@"
