package tests

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// regestoBinary is the command under test, built once for the whole run.
// Going through `go run` in each test recompiles it every time, which under
// load takes the package past `go test`'s default timeout.
var regestoBinary string

func TestMain(m *testing.M) {
	os.Exit(runTests(m))
}

// runTests is separate from TestMain so its deferred cleanup runs before
// os.Exit.
func runTests(m *testing.M) int {
	// Under the temporary directory, so the engine recognizes itself as a build
	// that must not be recorded in a schedule, as it does under `go run`.
	dir, err := os.MkdirTemp("", "regesto-tests-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll(dir)

	regestoBinary = filepath.Join(dir, "regesto")
	build := exec.Command("go", "build", "-buildvcs=false", "-o", regestoBinary, "./cmd/regesto")
	build.Dir = ".."
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build regesto: %v\n%s", err, out)
		return 1
	}
	return m.Run()
}

// regestoCommand prepares a run of the built binary from the repository root.
func regestoCommand(t *testing.T, args ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(regestoBinary, args...)
	cmd.Dir = repoRoot(t)
	return cmd
}
