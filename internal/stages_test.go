package internal

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"

	tester_utils_testing "github.com/codecrafters-io/tester-utils/testing"
)

// buildPassAll builds the program pass_all runs (test_helpers/tokenizer) once.
func buildPassAll(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "tokenizer")
	cmd := exec.Command("go", "build", "-o", bin, "./test_helpers/tokenizer")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("building test_helpers/tokenizer: %v\n%s", err, out)
	}
	t.Setenv("TOKENIZER_BIN", bin)
}

func TestStages(t *testing.T) {
	os.Setenv("CODECRAFTERS_RANDOM_SEED", "1234567890")
	buildPassAll(t)

	testCases := map[string]tester_utils_testing.TesterOutputTestCase{}
	for _, slug := range []string{"ri8", "ze2", "mf7", "nt6", "nx5", "vg4", "yw5", "oe1", "cu2", "ez9"} {
		testCases["pass_"+slug] = tester_utils_testing.TesterOutputTestCase{
			StageSlugs:          []string{slug},
			CodePath:            "./test_helpers/pass_all",
			ExpectedExitCode:    0,
			StdoutFixturePath:   "./test_helpers/fixtures/pass_" + slug,
			NormalizeOutputFunc: normalizeTesterOutput,
		}
	}
	testCases["pass_all"] = tester_utils_testing.TesterOutputTestCase{
		UntilStageSlug:      "ez9",
		CodePath:            "./test_helpers/pass_all",
		ExpectedExitCode:    0,
		StdoutFixturePath:   "./test_helpers/fixtures/pass_all",
		NormalizeOutputFunc: normalizeTesterOutput,
	}

	// Each scenario is pass_all with one mistake a learner could make, and the
	// stage that should catch it.
	mistakes := map[string]string{
		"count_lines":                "ri8",
		"trailing_newline":           "ze2",
		"decode_each_token":          "mf7",
		"strict_decode":              "nt6",
		"replace_per_byte":           "nt6",
		"replace_per_run":            "nt6",
		"print_none":                 "nx5",
		"longest_match":              "vg4",
		"rightmost_tie":              "vg4",
		"no_whole_token_shortcut":    "vg4",
		"byte_values_as_ranks":       "vg4",
		"merge_once":                 "vg4",
		"no_pretokenization":         "yw5",
		"no_lookahead":               "yw5",
		"ascii_letters_only":         "yw5",
		"gpt2_pattern_for_cl100k":    "oe1",
		"special_tokens_as_text":     "cu2",
		"no_disallowed_check":        "ez9",
		"allow_all_when_any_allowed": "ez9",
	}
	for mistake, slug := range mistakes {
		testCases["mistake_"+mistake] = tester_utils_testing.TesterOutputTestCase{
			StageSlugs:          []string{slug},
			CodePath:            "./test_helpers/scenarios/" + mistake,
			ExpectedExitCode:    1,
			StdoutFixturePath:   "./test_helpers/fixtures/mistake_" + mistake,
			NormalizeOutputFunc: normalizeTesterOutput,
		}
	}

	tester_utils_testing.TestTesterOutput(t, testerDefinition, testCases)
}

var tempDirRegexp = regexp.MustCompile(`/tmp/tokenizer\d+`)

func normalizeTesterOutput(testerOutput []byte) []byte {
	return tempDirRegexp.ReplaceAll(testerOutput, []byte("/tmp/tokenizer"))
}
