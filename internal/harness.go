package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/codecrafters-io/tester-utils/executable"
	"github.com/codecrafters-io/tester-utils/logger"
	"github.com/codecrafters-io/tester-utils/test_case_harness"
	"github.com/codecrafters-io/tokenizer-pilot-tester/internal/tiktoken"
)

// tokenizerRunner runs the learner's program in a fresh working directory,
// where the vocabulary files it loads are written.
type tokenizerRunner struct {
	logger     *logger.Logger
	executable *executable.Executable
	workDir    string
	caseNumber int
}

func newTokenizerRunner(harness *test_case_harness.TestCaseHarness) (*tokenizerRunner, error) {
	workDir, err := os.MkdirTemp("", "tokenizer")
	if err != nil {
		return nil, err
	}
	harness.RegisterTeardownFunc(func() { os.RemoveAll(workDir) })
	harness.Executable.WorkingDir = workDir
	return &tokenizerRunner{logger: harness.Logger, executable: harness.Executable, workDir: workDir}, nil
}

// startCase logs the name of the next test case.
func (r *tokenizerRunner) startCase(name string) {
	r.caseNumber++
	r.logger.Infof("Test case %d: %s", r.caseNumber, name)
}

// writeVocabulary writes <name>.tiktoken and logs each line with the bytes it stands for.
func (r *tokenizerRunner) writeVocabulary(name string, v *tiktoken.Vocabulary) error {
	fileName := name + ".tiktoken"
	r.logger.Infof("Writing %s (%d lines):", fileName, len(v.Tokens))
	for _, line := range strings.Split(strings.TrimSuffix(string(v.Serialize()), "\n"), "\n") {
		fields := strings.Fields(line)
		b, _ := tiktoken.ParseTiktokenFile([]byte(line))
		r.logger.Infof("  %-14s  # %s", strings.Join(fields, " "), formatBytes(b.Tokens[0].Bytes))
	}
	return os.WriteFile(filepath.Join(r.workDir, fileName), v.Serialize(), 0644)
}

// writeVocabularySummary writes <name>.tiktoken and logs only the lines worth reading:
// every multi-byte token, after a note that the 256 single bytes are there too.
func (r *tokenizerRunner) writeVocabularySummary(name string, v *tiktoken.Vocabulary) error {
	fileName := name + ".tiktoken"
	r.logger.Infof("Writing %s: all 256 single bytes (ranks 0-255, shuffled) and these %d tokens:", fileName, len(v.Tokens)-256)
	for _, t := range v.SortedByRank() {
		if len(t.Bytes) > 1 {
			r.logger.Infof("  %s  # %s", strings.TrimSuffix(string(tiktoken.NewVocabulary([]tiktoken.Token{t}).Serialize()), "\n"), formatBytes(t.Bytes))
		}
	}
	return os.WriteFile(filepath.Join(r.workDir, fileName), v.Serialize(), 0644)
}

// writeEncodingFile writes a real encoding's .tiktoken file.
func (r *tokenizerRunner) writeEncodingFile(e *tiktoken.Encoding) error {
	r.logger.Infof("Writing %s.tiktoken (the real file, %d tokens)", e.Name, len(e.Vocab.Tokens))
	return os.WriteFile(filepath.Join(r.workDir, e.Name+".tiktoken"), e.File, 0644)
}

// run logs the command, then runs it. A timeout or a failure to start is
// returned as an error; anything else is for the assertions to judge.
func (r *tokenizerRunner) run(args ...string) (executable.ExecutableResult, error) {
	quoted := []string{"./" + filepath.Base(r.executable.Path)}
	for _, arg := range args {
		quoted = append(quoted, shellQuote(arg))
	}
	r.logger.Infof("$ %s", strings.Join(quoted, " "))
	result, err := r.executable.Run(args...)
	if err != nil {
		if strings.Contains(err.Error(), "timed out") {
			return result, fmt.Errorf("Your program didn't exit within %d seconds", r.executable.TimeoutInMilliseconds/1000)
		}
		return result, err
	}
	return result, nil
}

// shellQuote quotes an argument the way a learner could paste it into bash.
func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	plain := true
	printable := utf8.ValidString(s)
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("_-./=,:+@%", c)) {
			plain = false
		}
		if c < 0x20 || c == 0x7f || (c >= 0x80 && c < 0xa0) || c == '\'' {
			printable = false
		}
	}
	if plain {
		return s
	}
	if printable {
		return "'" + s + "'"
	}
	var sb strings.Builder
	sb.WriteString("$'")
	for i := 0; i < len(s); {
		c, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case c == utf8.RuneError && size == 1:
			fmt.Fprintf(&sb, `\x%02x`, s[i])
		case c == '\n':
			sb.WriteString(`\n`)
		case c == '\t':
			sb.WriteString(`\t`)
		case c == '\r':
			sb.WriteString(`\r`)
		case c == '\\':
			sb.WriteString(`\\`)
		case c == '\'':
			sb.WriteString(`\'`)
		case c < 0x20 || c == 0x7f:
			fmt.Fprintf(&sb, `\x%02x`, c)
		case c >= 0x80 && c < 0xa0:
			fmt.Fprintf(&sb, `\u%04x`, c)
		default:
			sb.WriteString(s[i : i+size])
		}
		i += size
	}
	sb.WriteString("'")
	return sb.String()
}

// formatBytes shows bytes the way Python shows a bytes object.
func formatBytes(b []byte) string {
	var sb strings.Builder
	sb.WriteString(`b"`)
	for _, c := range b {
		switch {
		case c == '"' || c == '\\':
			sb.WriteByte('\\')
			sb.WriteByte(c)
		case c == '\n':
			sb.WriteString(`\n`)
		case c == '\t':
			sb.WriteString(`\t`)
		case c == '\r':
			sb.WriteString(`\r`)
		case c >= 0x20 && c < 0x7f:
			sb.WriteByte(c)
		default:
			fmt.Fprintf(&sb, `\x%02x`, c)
		}
	}
	sb.WriteString(`"`)
	return sb.String()
}

func idsString(ids []int) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = fmt.Sprint(id)
	}
	return strings.Join(parts, " ")
}
