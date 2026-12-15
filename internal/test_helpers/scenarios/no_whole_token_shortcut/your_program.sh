#!/bin/sh
# pass_all with one mistake: no_whole_token_shortcut
export TOKENIZER_BUG=no_whole_token_shortcut
exec "$(dirname "$0")/../../pass_all/your_program.sh" "$@"
