#!/bin/sh
# pass_all with one mistake: special_tokens_as_text
export TOKENIZER_BUG=special_tokens_as_text
exec "$(dirname "$0")/../../pass_all/your_program.sh" "$@"
