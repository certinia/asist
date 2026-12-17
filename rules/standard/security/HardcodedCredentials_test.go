package security

import (
	"reflect"
	"testing"

	"github.com/certinia/asist/files"
	"github.com/certinia/asist/regexrulehelper"
)

func TestHardcodedCredentialsRule_WhenLinesHaveManyAssignmentStyles_ReturnsSameOccurrencesAsRulePattern(t *testing.T) {
	// Given
	lineTexts := []string{
		"String password = 'abc';",
		"String apiKey=\"abc\";",
		"private static final String CLIENT_SECRET   =   'abc';",
		"String s = 'password = \"abc\"';",
		"// String sessionToken = 'abc';",
		"Map<String, String> m = new Map<String, String>{ 'password' => 'abc' };",
		"request.setHeader('Authorization', 'Bearer abc');",
		"config.password: 'abc'",
		"if (password == 'abc') {",
		"String username = getUsername();",
		"Integer count = 1;",
		"",
	}
	mockLines := []files.Line{}
	for index, text := range lineTexts {
		mockLines = append(mockLines, files.Line{LineNumber: index + 1, Text: text})
	}
	mockFile := files.File{Lines: mockLines, FileName: "Credentials.cls"}
	rule := NewHardcodedCredentialsRule()
	expectedResult := regexrulehelper.FindOccurancesForFile(mockFile, rule.GetMetadata(), true)

	// When
	actualResult := rule.Run(mockFile)

	// Then
	if len(expectedResult) == 0 {
		t.Fatalf("Rule pattern should find occurrences in the test lines!")
	}
	if !reflect.DeepEqual(actualResult, expectedResult) {
		t.Errorf("%s Actual: %+v, Expected: %+v", "Occurrences should be the same as the rule pattern gives on all lines!", actualResult, expectedResult)
	}
}
