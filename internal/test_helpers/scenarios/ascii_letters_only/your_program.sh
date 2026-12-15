#!/bin/sh
# pass_all with one mistake: ascii_letters_only
export TOKENIZER_BUG=ascii_letters_only
exec "$(dirname "$0")/../../pass_all/your_program.sh" "$@"
