#!/bin/sh
# pass_all with one mistake: no_disallowed_check
export TOKENIZER_BUG=no_disallowed_check
exec "$(dirname "$0")/../../pass_all/your_program.sh" "$@"
