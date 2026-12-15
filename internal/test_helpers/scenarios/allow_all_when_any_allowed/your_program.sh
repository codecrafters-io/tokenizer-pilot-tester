#!/bin/sh
# pass_all with one mistake: allow_all_when_any_allowed
export TOKENIZER_BUG=allow_all_when_any_allowed
exec "$(dirname "$0")/../../pass_all/your_program.sh" "$@"
