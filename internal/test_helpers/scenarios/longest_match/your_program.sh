#!/bin/sh
# pass_all with one mistake: longest_match
export TOKENIZER_BUG=longest_match
exec "$(dirname "$0")/../../pass_all/your_program.sh" "$@"
