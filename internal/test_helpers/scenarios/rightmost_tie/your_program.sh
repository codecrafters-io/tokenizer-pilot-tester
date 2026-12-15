#!/bin/sh
# pass_all with one mistake: rightmost_tie
export TOKENIZER_BUG=rightmost_tie
exec "$(dirname "$0")/../../pass_all/your_program.sh" "$@"
