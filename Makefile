.PHONY: release build test record_fixtures test_with_tokenizer record_tiktoken_answers copy_course_file update_tester_utils

current_version_number := $(shell git tag --list "v*" | sort -V | tail -n 1 | cut -c 2-)
next_version_number := $(shell echo $$(($(current_version_number)+1)))

release:
	git tag v$(next_version_number)
	git push origin main v$(next_version_number)

build:
	go build -o dist/main.out ./cmd/tester

test:
	go test -count=1 -v ./internal/...

record_fixtures:
	CODECRAFTERS_RECORD_FIXTURES=true make test

test_with_tokenizer: build
	CODECRAFTERS_REPOSITORY_DIR=$(shell pwd)/internal/test_helpers/pass_all \
	CODECRAFTERS_TEST_CASES_JSON='[{"slug":"ri8","tester_log_prefix":"stage-1","title":"Stage #1: Load a vocabulary"},{"slug":"ze2","tester_log_prefix":"stage-2","title":"Stage #2: Decode a single token"},{"slug":"mf7","tester_log_prefix":"stage-3","title":"Stage #3: Decode tokens to text"},{"slug":"nt6","tester_log_prefix":"stage-4","title":"Stage #4: Decode broken UTF-8"},{"slug":"nx5","tester_log_prefix":"stage-5","title":"Stage #5: Encode a single token"},{"slug":"vg4","tester_log_prefix":"stage-6","title":"Stage #6: Merge bytes with BPE"},{"slug":"yw5","tester_log_prefix":"stage-7","title":"Stage #7: Split text with the GPT-2 pattern"},{"slug":"oe1","tester_log_prefix":"stage-8","title":"Stage #8: Split text with the GPT-4 pattern"},{"slug":"cu2","tester_log_prefix":"stage-9","title":"Stage #9: Encode special tokens"},{"slug":"ez9","tester_log_prefix":"stage-10","title":"Stage #10: Reject disallowed special tokens"}]' \
	$(shell pwd)/dist/main.out

# Needs Python with tiktoken and regex installed.
record_tiktoken_answers:
	cd internal/tiktoken/testdata && python record_answers.py ../data > answers.json

copy_course_file:
	cp ../build-your-own-tokenizer-pilot/course-definition.yml internal/test_helpers/course_definition.yml

update_tester_utils:
	go get -u github.com/codecrafters-io/tester-utils
