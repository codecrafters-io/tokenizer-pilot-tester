#!/bin/sh
# pass_all with one mistake: trailing_newline
export TOKENIZER_BUG=trailing_newline
exec "$(dirname "$0")/../../pass_all/your_program.sh" "$@"
