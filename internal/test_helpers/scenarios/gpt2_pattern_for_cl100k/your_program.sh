#!/bin/sh
# pass_all with one mistake: gpt2_pattern_for_cl100k
export TOKENIZER_BUG=gpt2_pattern_for_cl100k
exec "$(dirname "$0")/../../pass_all/your_program.sh" "$@"
