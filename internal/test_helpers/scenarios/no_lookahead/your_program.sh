#!/bin/sh
# pass_all with one mistake: no_lookahead
export TOKENIZER_BUG=no_lookahead
exec "$(dirname "$0")/../../pass_all/your_program.sh" "$@"
