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

func libraryRun(t *testing.T, args ...string) (int, string) {
	t.Helper()
	libraryRegisterOnce.Do(func() {
		if err := extension.LibraryRegister(Library()); err != nil {
			t.Fatal(err)
		}
	})
	var output bytes.Buffer
	code := cx.ProgramRun(append(args, "testdata/screen.cx"), cx.ProgramRunOptions{ProgramRunOptionsStdoutWriter: &output, ProgramRunOptionsStderrWriter: &output})
	return code, output.String()
}

// testdata/screen.cx draws on a simulated screen through a cx that registers
// the library, reads the cells back and reads the posted keys.
func TestLibraryProgramSimulatedScreen(t *testing.T) {
	const want = "open true \nsize 40 10\ncell x 16711680 16777230 33\ncell l -1 -1 0\nevent 1 256 97 0 40 10\nevent 1 260 0 2 40 10\nevent 0 0 0 0 40 10\nclosed 3\n"
	if code, output := libraryRun(t, "--enable=tcell"); code != 0 || output != want {
		t.Errorf("exit %d, output %q, want %q", code, output, want)
	}
	if screenOpened != nil {
		t.Error("the screen is open after the run")
	}
}

// The library reaches the terminal, so a run without --enable=tcell is
// refused, and vm refuses its functions by name.
func TestLibraryProgramRefused(t *testing.T) {
	for _, run := range []struct {
		args   []string
		code   int
		output string
	}{
		{nil, valuetypes.CXRuntimeLibraryDisabled, "library tcell is not enabled, enable it with --enable=tcell"},
		{[]string{"--enable=tcell", "--executor=vm"}, valuetypes.CXRuntimeNotImplemented, "cannot run on vm: opcode outside subset tcell.ScreenOpenSimulated"},
	} {
		if code, output := libraryRun(t, run.args...); code != run.code || !strings.Contains(output, run.output) {
			t.Errorf("%v: exit %d, output %q", run.args, code, output)
		}
	}
}
