#!/bin/sh
# pass_all with one mistake: byte_values_as_ranks
export TOKENIZER_BUG=byte_values_as_ranks
exec "$(dirname "$0")/../../pass_all/your_program.sh" "$@"
