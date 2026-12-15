#!/bin/sh
# pass_all with one mistake: count_lines
export TOKENIZER_BUG=count_lines
exec "$(dirname "$0")/../../pass_all/your_program.sh" "$@"
