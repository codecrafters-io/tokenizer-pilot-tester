#!/bin/sh
# pass_all with one mistake: replace_per_byte
export TOKENIZER_BUG=replace_per_byte
exec "$(dirname "$0")/../../pass_all/your_program.sh" "$@"
