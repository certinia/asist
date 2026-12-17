package files

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestGetAllFilePaths_WhenValidInput_ReturnsFilePaths(t *testing.T) {
	//Given
	mockRootPath := "./testData"
	isGitIgnoreDisabled := true
	isForceIgnoreDisabled := true
	MOCKED_FILE_OPTIONS := FileOptions{
		RootPath:        mockRootPath,
		DontGitIgnore:   isGitIgnoreDisabled,
		DontForceIgnore: isForceIgnoreDisabled,
	}

	filepath1, _ := filepath.Abs("./testData/sampleField-meta.xml")
	filepath2, _ := filepath.Abs("./testData/testFile.cls")
	filepath3, _ := filepath.Abs("./testData/testFile2.cls")
	expectedResult := []string{filepath1, filepath2, filepath3}

	//When
	actualResult, _ := GetAllFilePaths(MOCKED_FILE_OPTIONS)

	//Then
	if !reflect.DeepEqual(actualResult, expectedResult) {
		t.Errorf("%s Actual: %+v, Expected: %+v", "Filepaths are mismatched!", actualResult, expectedResult)
	}
}

func TestGetAllFilePaths_WhenOsStatFails_ReturnsError(t *testing.T) {
	//Given
	mockRootPath := "./invalid/path"
	isGitIgnoreDisabled := true
	isForceIgnoreDisabled := true
	MOCKED_FILE_OPTIONS := FileOptions{
		RootPath:        mockRootPath,
		DontGitIgnore:   isGitIgnoreDisabled,
		DontForceIgnore: isForceIgnoreDisabled,
	}
	expectedResult := []string{}

	//When
	actualResult, err := GetAllFilePaths(MOCKED_FILE_OPTIONS)

	//Then
	if err == nil {
		t.Errorf("Expected error but got nil")
	}
	if len(actualResult) != len(expectedResult) {
		t.Errorf("%s Actual: %+v, Expected: %+v", "Filepaths are mismatched!", actualResult, expectedResult)
	}
}

func TestGetAllFilePaths_WhenSingleFileScans_ReturnsSameFilePath(t *testing.T) {
	//Given
	mockFilePath := "./testData/testFile.cls"
	expectedFiles := []string{mockFilePath}

	//When
	actualFiles, _ := GetAllFilePaths(FileOptions{RootPath: mockFilePath})

	//Then
	if !reflect.DeepEqual(actualFiles, expectedFiles) {
		t.Errorf("Actual %+v, Expected %+v FilePaths are mismatched!", actualFiles, expectedFiles)
	}
}

func TestGetAllFilePaths_WhenFolderIsIgnored_DoesNotWalkIntoIt(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs a folder that the current user cannot read")
	}

	//Given
	mockRootPath := t.TempDir()
	unreadableFolder := filepath.Join(mockRootPath, "ignored", "unreadable")
	keptFile := filepath.Join(mockRootPath, "kept", "testFile.cls")
	gitignoreFile := filepath.Join(mockRootPath, ".gitignore")
	os.MkdirAll(unreadableFolder, 0o755)
	os.MkdirAll(filepath.Dir(keptFile), 0o755)
	os.WriteFile(filepath.Join(mockRootPath, "ignored", "testFile.cls"), []byte(""), 0o644)
	os.WriteFile(keptFile, []byte(""), 0o644)
	os.WriteFile(gitignoreFile, []byte("ignored/\n"), 0o644)
	os.Chmod(unreadableFolder, 0o000)
	t.Cleanup(func() { os.Chmod(unreadableFolder, 0o755) })
	expectedResult := []string{gitignoreFile, keptFile}

	//When
	actualResult, err := GetAllFilePaths(FileOptions{RootPath: mockRootPath})

	//Then
	if err != nil {
		t.Errorf("Expected no error but got %v", err)
	}
	if !reflect.DeepEqual(actualResult, expectedResult) {
		t.Errorf("%s Actual: %+v, Expected: %+v", "Filepaths are mismatched!", actualResult, expectedResult)
	}
}
