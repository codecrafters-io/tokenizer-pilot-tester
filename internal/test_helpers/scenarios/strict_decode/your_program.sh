#!/bin/sh
# pass_all with one mistake: strict_decode
export TOKENIZER_BUG=strict_decode
exec "$(dirname "$0")/../../pass_all/your_program.sh" "$@"
