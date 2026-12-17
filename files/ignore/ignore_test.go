package ignore

import (
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/certinia/asist/utils"
	gogitignore "github.com/go-git/go-git/v5/plumbing/format/gitignore"
)

const TEST_ENVIRONMENT_DIRECTORY = "testData"

func TestMain(m *testing.M) {
	//Preparing setup
	createTestEnvironment()
	//Exit test case with exited code
	exitCode := m.Run()
	//Cleaning all the setup
	utils.DeleteFolder(TEST_ENVIRONMENT_DIRECTORY)
	//Exit process
	os.Exit(exitCode)
}

func TestGetIgnoreFilesPatterns_WhenGitIgnoreAndForceIgnoreEnabled_ReturnsFilesInIgnoreList(t *testing.T) {
	//Given
	currentAbsolutePath, _ := filepath.Abs(TEST_ENVIRONMENT_DIRECTORY)
	expectedIgnoredFilePath := currentAbsolutePath + "/testDataForGitIgnore.txt"
	fileOptions := IgnoreOptions{
		RootPath:        currentAbsolutePath,
		DontGitIgnore:   false,
		DontForceIgnore: false,
	}

	//When
	ignoreList, _ := GetIgnoreFilesPatterns(fileOptions)

	//Then
	actualResult := ignoreList.Match(strings.Split(filepath.ToSlash(expectedIgnoredFilePath), "/"), false)
	if !actualResult {
		t.Errorf("Ignore list doesn't have entry of testDataForGitIgnore!!!")
	}
}

func TestCreateIgnoreList_WhenGitIgnoreAndForceIgnoreDisabled_ReturnsFilesExcludedFromIgnoreList(t *testing.T) {
	//Given
	currentAbsolutePath, _ := filepath.Abs(TEST_ENVIRONMENT_DIRECTORY)
	fileOptions := IgnoreOptions{
		RootPath:        currentAbsolutePath,
		DontGitIgnore:   true,
		DontForceIgnore: true,
	}

	//When
	actualIgnoreList, _ := GetIgnoreFilesPatterns(fileOptions)

	//Then
	if actualIgnoreList != nil {
		t.Errorf("Should not found the match for disabled git,force ignore files!")
	}
}

func TestGetIgnoreFilesPatterns_WhenIgnoreFileIsInSubfolder_ReturnsMatchOnlyInsideThatFolder(t *testing.T) {
	//Given
	currentAbsolutePath, _ := filepath.Abs(TEST_ENVIRONMENT_DIRECTORY)
	fileOptions := IgnoreOptions{
		RootPath:        currentAbsolutePath,
		DontGitIgnore:   false,
		DontForceIgnore: false,
	}

	//When
	ignoreList, err := GetIgnoreFilesPatterns(fileOptions)

	//Then
	if err != nil {
		t.Fatalf("Ignore files are not read: %v", err)
	}
	if !ignoreList.Match([]string{"subfolder", "nestedIgnored.txt"}, false) {
		t.Errorf("Pattern of the ignore file in the subfolder is not applied inside that folder!")
	}
	if ignoreList.Match([]string{"nestedIgnored.txt"}, false) {
		t.Errorf("Pattern of the ignore file in the subfolder is applied outside that folder!")
	}
}

func TestParsePattern_WhenAnyPatternAndPath_ReturnsSameResultAsGoGitPattern(t *testing.T) {
	//Given
	random := rand.New(rand.NewSource(1))
	patternParts := []string{"", "a", "b", "c.txt", "*", "**", "*.txt", "a?", "[ab]", "a\\ ", "a b"}
	pathParts := []string{"a", "b", "c.txt", "ab", "a b", "a ", "*"}
	pick := func(parts []string, maxCount int) []string {
		picked := []string{}
		for count := random.Intn(maxCount + 1); count > 0; count-- {
			picked = append(picked, parts[random.Intn(len(parts))])
		}
		return picked
	}

	for i := 0; i < 200000; i++ {
		line := []string{"", "!"}[random.Intn(2)] + strings.Join(pick(patternParts, 4), "/") + []string{"", "/", " ", "/ "}[random.Intn(4)]
		domain := pick(pathParts, 2)
		path := append(pick(pathParts, 2), pick(pathParts, 4)...)
		if random.Intn(2) == 0 {
			path = append(slices.Clone(domain), pick(pathParts, 4)...)
		}
		isDir := random.Intn(2) == 0

		//When
		actualResult := parsePattern(line, domain).Match(path, isDir)

		//Then
		expectedResult := gogitignore.ParsePattern(line, domain).Match(path, isDir)
		if actualResult != expectedResult {
			t.Fatalf("pattern %q with domain %q on path %q (isDir %v): got %v, go-git gives %v", line, domain, path, isDir, actualResult, expectedResult)
		}
	}
}

func createTestEnvironment() {
	utils.CreateFolder(TEST_ENVIRONMENT_DIRECTORY)
	utils.WriteFile(TEST_ENVIRONMENT_DIRECTORY+"/.gitignore", []byte("testDataForGitIgnore.txt"))
	utils.WriteFile(TEST_ENVIRONMENT_DIRECTORY+"/testDataForGitIgnore.txt", []byte("Sample data for the gitignore functionality!!"))
	utils.CreateFolder(TEST_ENVIRONMENT_DIRECTORY + "/subfolder")
	utils.WriteFile(TEST_ENVIRONMENT_DIRECTORY+"/subfolder/.gitignore", []byte("nestedIgnored.txt"))
}
