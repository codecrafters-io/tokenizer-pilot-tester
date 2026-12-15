package internal

import (
	"github.com/codecrafters-io/tester-utils/tester_definition"
)

var testerDefinition = tester_definition.TesterDefinition{
	AntiCheatTestCases: []tester_definition.TestCase{},
	ExecutableFileName: "your_program.sh",
	TestCases: []tester_definition.TestCase{
		{Slug: "ri8", TestFunc: testLoadAVocabulary},
		{Slug: "ze2", TestFunc: testDecodeASingleToken},
		{Slug: "mf7", TestFunc: testDecodeTokensToText},
		{Slug: "nt6", TestFunc: testDecodeBrokenUTF8},
		{Slug: "nx5", TestFunc: testEncodeASingleToken},
		{Slug: "vg4", TestFunc: testMergeBytesWithBPE},
		{Slug: "yw5", TestFunc: testSplitTextWithTheGPT2Pattern},
		{Slug: "oe1", TestFunc: testSplitTextWithTheGPT4Pattern},
		{Slug: "cu2", TestFunc: testEncodeSpecialTokens},
		{Slug: "ez9", TestFunc: testRejectDisallowedSpecialTokens},
	},
}
