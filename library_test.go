package cxtcell

import (
	"bytes"
	"strings"
	"sync"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	cx "github.com/skycoin/skycoin-cx/t11-cx-command-cx"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

var libraryRegisterOnce sync.Once

func libraryRegister(t *testing.T) {
	t.Helper()
	libraryRegisterOnce.Do(func() {
		if err := extension.LibraryRegister(Library()); err != nil {
			t.Fatal(err)
		}
	})
}

func libraryRun(t *testing.T, args ...string) (int, string) {
	t.Helper()
	libraryRegister(t)
	var output bytes.Buffer
	code := cx.ProgramRun(append(args, "testdata/screen.cx"), cx.ProgramRunOptions{ProgramRunOptionsStdoutWriter: &output, ProgramRunOptionsStderrWriter: &output})
	return code, output.String()
}

// testdata/screen.cx draws on a simulated screen through a cx that registers
// the library, reads the cells back and reads the posted keys.
func TestLibraryProgramSimulatedScreen(t *testing.T) {
	const want = "open true \nsize 40 10\ncell x 16711680 16777230 33\ncell l -1 -1 0\nevent 1 256 97 0 40 10\nevent 1 260 0 2 40 10\nevent 0 0 0 0 40 10\nclosed 3\n"
	for _, executor := range []string{"old", "vm"} {
		if code, output := libraryRun(t, "--enable=tcell", "--executor="+executor); code != 0 || output != want {
			t.Errorf("%s: exit %d, output %q, want %q", executor, code, output, want)
		}
	}
	if len(programScreens) != 0 {
		t.Error("the screen is open after the run")
	}
}

// The library reaches the terminal, so a run without --enable=tcell is refused.
func TestLibraryProgramRefused(t *testing.T) {
	code, output := libraryRun(t)
	if code != valuetypes.CXRuntimeLibraryDisabled || !strings.Contains(output, "library tcell is not enabled, enable it with --enable=tcell") {
		t.Errorf("exit %d, output %q", code, output)
	}
}
