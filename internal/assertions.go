package internal

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"github.com/codecrafters-io/tester-utils/bytes_diff_visualizer"
	"github.com/codecrafters-io/tester-utils/executable"
	"github.com/codecrafters-io/tester-utils/logger"
)

// describeToken explains what a token id stands for in failure messages.
type describeToken func(id int) string

func assertExitedCleanly(result executable.ExecutableResult) error {
	if result.ExitCode != 0 {
		return fmt.Errorf("Expected exit code 0, got %d (your program crashed or reported an error)", result.ExitCode)
	}
	return nil
}

// parseIds reads space-separated token ids, with an optional trailing newline.
func parseIds(stdout []byte) ([]int, error) {
	text := strings.TrimSuffix(string(stdout), "\n")
	ids := []int{}
	for _, field := range strings.Fields(text) {
		id, err := strconv.Atoi(field)
		if err != nil {
			return nil, fmt.Errorf("Expected token ids separated by spaces, got %q (%q isn't an integer)", string(stdout), field)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// compareIds returns "" when the ids match, or a message naming the first
// position where they differ.
func compareIds(expected []int, actual []int, describe describeToken) string {
	for i := 0; i < len(expected) || i < len(actual); i++ {
		if i < len(expected) && i < len(actual) && expected[i] == actual[i] {
			continue
		}
		var detail string
		switch {
		case i >= len(actual):
			detail = fmt.Sprintf("your output stopped after %d ids; expected next: %d (%s)", len(actual), expected[i], describe(expected[i]))
		case i >= len(expected):
			detail = fmt.Sprintf("expected %d ids, but your output continues with %d (%s)", len(expected), actual[i], describe(actual[i]))
		default:
			detail = fmt.Sprintf("expected %d (%s), got %d (%s)", expected[i], describe(expected[i]), actual[i], describe(actual[i]))
		}
		return fmt.Sprintf("Expected ids %q, got %q.\nFirst difference at position %d: %s", idsString(expected), idsString(actual), i+1, detail)
	}
	return ""
}

func assertIds(result executable.ExecutableResult, expected []int, describe describeToken) error {
	if err := assertExitedCleanly(result); err != nil {
		return err
	}
	if len(bytes.TrimSpace(result.Stdout)) == 0 && len(expected) > 0 {
		return fmt.Errorf("Expected %q on stdout, got no output", idsString(expected))
	}
	actual, err := parseIds(result.Stdout)
	if err != nil {
		return err
	}
	if msg := compareIds(expected, actual, describe); msg != "" {
		return fmt.Errorf("%s", msg)
	}
	return nil
}

// assertRawBytes expects stdout to be exactly the given bytes, with nothing added.
func assertRawBytes(log *logger.Logger, result executable.ExecutableResult, expected []byte) error {
	if err := assertExitedCleanly(result); err != nil {
		return err
	}
	actual := result.Stdout
	if bytes.Equal(actual, expected) {
		return nil
	}
	if len(actual) == 0 {
		return fmt.Errorf("Expected %s on stdout, got no output", formatBytes(expected))
	}
	if bytes.HasPrefix(actual, expected) && bytes.TrimSpace(actual[len(expected):]) == nil {
		return fmt.Errorf("Expected exactly %s on stdout, got %s.\nYour output has %s added after the bytes; write the raw bytes with nothing after them", formatBytes(expected), formatBytes(actual), formatBytes(actual[len(expected):]))
	}
	for _, line := range bytes_diff_visualizer.VisualizeByteDiff(actual, expected) {
		log.Errorln(line)
	}
	first := 0
	for first < len(actual) && first < len(expected) && actual[first] == expected[first] {
		first++
	}
	return fmt.Errorf("Expected %s on stdout, got %s.\nFirst difference at byte %d", formatBytes(expected), formatBytes(actual), first)
}

// assertFailure expects a non-zero exit code and, if given, stderr containing substring.
func assertFailure(result executable.ExecutableResult, stderrSubstring string, reason string) error {
	if result.ExitCode == 0 {
		return fmt.Errorf("Expected a non-zero exit code because %s, got 0 (stdout: %q)", reason, string(result.Stdout))
	}
	if len(bytes.TrimSpace(result.Stderr)) == 0 {
		return fmt.Errorf("Expected an error message on stderr because %s, got nothing on stderr", reason)
	}
	if stderrSubstring != "" && !strings.Contains(string(result.Stderr), stderrSubstring) {
		return fmt.Errorf("Expected stderr to contain %q, got %q", stderrSubstring, string(result.Stderr))
	}
	return nil
}
