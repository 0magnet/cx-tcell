package cxtcell

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	cx "github.com/skycoin/skycoin-cx/t11-cx-command-cx"
)

const screenTestDeadline = 20 * time.Second

// screenTestHost is the screen a host gives one program. It keeps what the
// program draws and gives the keys the test sends.
type screenTestHost struct {
	screenTestHostLock    sync.Mutex
	screenTestHostColumns int32
	screenTestHostDrawn   bytes.Buffer
	screenTestHostKeys    []byte
	screenTestHostRaw     bool
}

func (host *screenTestHost) ScreenSizeGet() (int32, int32) {
	host.screenTestHostLock.Lock()
	defer host.screenTestHostLock.Unlock()
	return host.screenTestHostColumns, 12
}

func (host *screenTestHost) ScreenWrite(sequence []byte) {
	host.screenTestHostLock.Lock()
	defer host.screenTestHostLock.Unlock()
	host.screenTestHostDrawn.Write(sequence)
}

func (host *screenTestHost) ScreenRawSet(raw bool) bool {
	host.screenTestHostLock.Lock()
	defer host.screenTestHostLock.Unlock()
	host.screenTestHostRaw = raw
	return true
}

func (host *screenTestHost) ScreenInputRead(buffer []byte) int {
	host.screenTestHostLock.Lock()
	defer host.screenTestHostLock.Unlock()
	count := copy(buffer, host.screenTestHostKeys)
	host.screenTestHostKeys = host.screenTestHostKeys[count:]
	return count
}

// screenTestHostKeySend types key on the screen.
func (host *screenTestHost) screenTestHostKeySend(key byte) {
	host.screenTestHostLock.Lock()
	defer host.screenTestHostLock.Unlock()
	host.screenTestHostKeys = append(host.screenTestHostKeys, key)
}

// screenTestHostDrawnWait fails unless text appears on the screen.
func (host *screenTestHost) screenTestHostDrawnWait(t *testing.T, text string) {
	t.Helper()
	for start := time.Now(); time.Since(start) < screenTestDeadline; time.Sleep(time.Millisecond) {
		host.screenTestHostLock.Lock()
		drawn := strings.Contains(host.screenTestHostDrawn.String(), text)
		host.screenTestHostLock.Unlock()
		if drawn {
			return
		}
	}
	t.Fatalf("%q was not drawn, so the program waits for another one", text)
}

// screenTestProgram is a program a test runs. Its output and code are read
// after screenTestProgramEnd closes.
type screenTestProgram struct {
	screenTestProgramOutput bytes.Buffer
	screenTestProgramCode   int
	screenTestProgramStop   context.CancelFunc
	screenTestProgramEnd    chan struct{}
}

// screenTestProgramStart runs a program that opens its screen, draws text and
// prints the size, the first key it gets and the first cell.
func screenTestProgramStart(t *testing.T, host *screenTestHost, text string) *screenTestProgram {
	t.Helper()
	libraryRegister(t)
	path := filepath.Join(t.TempDir(), "draw.cx")
	if err := os.WriteFile(path, []byte(`package main

import "sys/tcell"

func main() {
	var opened bool
	var problem str
	opened, problem = tcell.ScreenOpen()
	printf("open %v %s\n", opened, problem)
	tcell.TextSet(0, 0, "`+text+`", -1, -1, 0)
	tcell.ScreenShow()
	var kind i32
	var key i32
	var character i32
	var modifiers i32
	var columns i32
	var rows i32
	for kind != 1 {
		kind, key, character, modifiers, columns, rows = tcell.EventRead(-1)
	}
	var cell str
	var foreground i32
	var background i32
	var attributes i32
	cell, foreground, background, attributes = tcell.CellGet(0, 0)
	printf("size %d %d key %d cell %s\n", columns, rows, character, cell)
}
`), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	program := &screenTestProgram{screenTestProgramStop: stop, screenTestProgramEnd: make(chan struct{})}
	go func() {
		defer close(program.screenTestProgramEnd)
		program.screenTestProgramCode = cx.ProgramRun([]string{"--enable=tcell", path}, cx.ProgramRunOptions{
			ProgramRunOptionsStdoutWriter: &program.screenTestProgramOutput,
			ProgramRunOptionsStderrWriter: &program.screenTestProgramOutput,
			ProgramRunOptionsScreen:       host,
			ProgramRunOptionsStopContext:  ctx,
		})
	}()
	t.Cleanup(stop)
	return program
}

// screenTestProgramEndWait fails unless the program ends with code and output.
func (program *screenTestProgram) screenTestProgramEndWait(t *testing.T, code int, output string) {
	t.Helper()
	select {
	case <-program.screenTestProgramEnd:
	case <-time.After(screenTestDeadline):
		t.Fatal("the program did not end")
	}
	if printed := program.screenTestProgramOutput.String(); program.screenTestProgramCode != code || printed != output {
		t.Errorf("the program returned %d and printed %q, want %d and %q", program.screenTestProgramCode, printed, code, output)
	}
}

// Programs draw at the same time, each on the screen its host gave it and
// with its own keys. The stop of one that waits for a key closes its screen
// only.
func TestLibraryProgramsConcurrent(t *testing.T) {
	stoppedHost, firstHost, secondHost := &screenTestHost{screenTestHostColumns: 30}, &screenTestHost{screenTestHostColumns: 40}, &screenTestHost{screenTestHostColumns: 50}
	stopped := screenTestProgramStart(t, stoppedHost, "north")
	stoppedHost.screenTestHostDrawnWait(t, "north")
	first := screenTestProgramStart(t, firstHost, "east")
	firstHost.screenTestHostDrawnWait(t, "east")
	second := screenTestProgramStart(t, secondHost, "west")
	secondHost.screenTestHostDrawnWait(t, "west")

	stopped.screenTestProgramStop()
	stopped.screenTestProgramEndWait(t, valuetypes.CXRuntimeStopped, "open true \n")
	for _, host := range []struct {
		screen *screenTestHost
		raw    bool
	}{{stoppedHost, false}, {firstHost, true}, {secondHost, true}} {
		host.screen.screenTestHostLock.Lock()
		if host.screen.screenTestHostRaw != host.raw {
			t.Errorf("the screen of %d columns is raw %v, want %v", host.screen.screenTestHostColumns, !host.raw, host.raw)
		}
		host.screen.screenTestHostLock.Unlock()
	}

	secondHost.screenTestHostKeySend('w')
	second.screenTestProgramEndWait(t, valuetypes.CXSuccess, "open true \nsize 50 12 key 119 cell w\n")
	firstHost.screenTestHostKeySend('e')
	first.screenTestProgramEndWait(t, valuetypes.CXSuccess, "open true \nsize 40 12 key 101 cell e\n")
	if strings.Contains(firstHost.screenTestHostDrawn.String(), "west") || strings.Contains(secondHost.screenTestHostDrawn.String(), "east") {
		t.Error("a program drew on the screen of another")
	}
	if len(programScreens) != 0 {
		t.Errorf("%d screens are kept after the runs", len(programScreens))
	}
}

// One program at a time draws on the terminal of the process.
func TestScreenOpenProcessTaken(t *testing.T) {
	screenProcessTaken.Store(true)
	defer screenProcessTaken.Store(false)
	programScreen := &ProgramScreen{}
	if opened, problem := programScreen.ScreenOpen(nil); opened || problem != "another program draws on the terminal of the process" {
		t.Errorf("opened %v, %q", opened, problem)
	}
}

// The screen of a host reports its new size to the program.
func TestScreenHostResize(t *testing.T) {
	host := &screenTestHost{screenTestHostColumns: 30}
	programScreen := &ProgramScreen{}
	if opened, problem := programScreen.ScreenOpen(host); !opened {
		t.Fatal(problem)
	}
	defer programScreen.ScreenClose()
	for programScreen.screenSizeEvent(t) != 30 {
	}
	host.screenTestHostLock.Lock()
	host.screenTestHostColumns = 60
	host.screenTestHostLock.Unlock()
	for programScreen.screenSizeEvent(t) != 60 {
	}
}

// screenSizeEvent returns the columns of the next resize.
func (programScreen *ProgramScreen) screenSizeEvent(t *testing.T) int32 {
	t.Helper()
	kind, _, _, _, columns, _ := programScreen.EventRead(int32(screenTestDeadline.Milliseconds()))
	if kind != EventKindResize {
		t.Fatalf("event %d, want a resize", kind)
	}
	return columns
}
