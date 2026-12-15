#!/bin/sh
# pass_all with one mistake: no_pretokenization
export TOKENIZER_BUG=no_pretokenization
exec "$(dirname "$0")/../../pass_all/your_program.sh" "$@"
