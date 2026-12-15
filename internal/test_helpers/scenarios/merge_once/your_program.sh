#!/bin/sh
# pass_all with one mistake: merge_once
export TOKENIZER_BUG=merge_once
exec "$(dirname "$0")/../../pass_all/your_program.sh" "$@"
