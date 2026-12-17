package errorhandler

import (
	"errors"
	"os"
	"os/exec"
	"testing"
)

const EXIT_IN_CHILD_PROCESS = "ASIST_TEST_EXIT_WITH_ERROR"

func TestExitWithError_WhenErrorTypeIsUnknown_ExitsWithInternalErrorCode(t *testing.T) {
	//Given
	var exitErr *exec.ExitError
	if os.Getenv(EXIT_IN_CHILD_PROCESS) == "1" {
		ExitWithError(errors.New("open .git/info/exclude: not a directory"))
		return
	}
	childProcess := exec.Command(os.Args[0], "-test.run=^TestExitWithError_WhenErrorTypeIsUnknown_ExitsWithInternalErrorCode$")
	childProcess.Env = append(os.Environ(), EXIT_IN_CHILD_PROCESS+"=1")

	//When
	err := childProcess.Run()

	//Then
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != int(ExitCodeInternalError) {
		t.Errorf("Process should exit with code %d for an error of unknown type, got: %v", ExitCodeInternalError, err)
	}
}
