#!/bin/sh
# pass_all with one mistake: print_none
export TOKENIZER_BUG=print_none
exec "$(dirname "$0")/../../pass_all/your_program.sh" "$@"
