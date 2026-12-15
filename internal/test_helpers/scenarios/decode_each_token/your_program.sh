#!/bin/sh
# pass_all with one mistake: decode_each_token
export TOKENIZER_BUG=decode_each_token
exec "$(dirname "$0")/../../pass_all/your_program.sh" "$@"
