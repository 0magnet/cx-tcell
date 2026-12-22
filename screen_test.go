package cxtcell

import (
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/vt"
)

// A simulated screen keeps what the cells were set to, colors, attributes
// and wide characters included, and reads back the keys posted to it in
// order without waiting.
func TestScreenSimulatedCellsAndKeys(t *testing.T) {
	programScreen := &ProgramScreen{}
	if opened, problem := programScreen.ScreenOpenSimulated(20, 5); !opened {
		t.Fatalf("open: %s", problem)
	}
	defer programScreen.ScreenClose()
	if opened, _ := programScreen.ScreenOpenSimulated(20, 5); opened {
		t.Error("a second screen opened")
	}
	if columns, rows := programScreen.ScreenSizeGet(); columns != 20 || rows != 5 {
		t.Errorf("size %d %d", columns, rows)
	}
	allAttributes := AttributeBold + AttributeDim + AttributeItalic + AttributeUnderline + AttributeBlink + AttributeReverse + AttributeStrikeThrough
	programScreen.CellSet(1, 1, "x", 0xFF0000, ColorPaletteFirst+14, allAttributes)
	programScreen.CellSet(2, 1, "", -1, 0x808080, 0)
	if width := programScreen.TextSet(3, 2, "a界b", -1, -1, AttributeBold); width != 4 {
		t.Errorf("TextSet width %d, want 4", width)
	}
	if width := programScreen.TextSet(18, 3, "long", -1, -1, 0); width != 2 {
		t.Errorf("TextSet at the right edge used %d columns, want 2", width)
	}
	programScreen.ScreenShow()
	for _, cell := range []struct {
		x, y                               int32
		text                               string
		foreground, background, attributes int32
	}{
		{1, 1, "x", 0xFF0000, ColorPaletteFirst + 14, allAttributes},
		{2, 1, "", ColorDefault, 0x808080, 0},
		{3, 2, "a", ColorDefault, ColorDefault, AttributeBold},
		{4, 2, "界", ColorDefault, ColorDefault, AttributeBold},
		{6, 2, "b", ColorDefault, ColorDefault, AttributeBold},
		{19, 3, "o", ColorDefault, ColorDefault, 0},
		{0, 0, "", ColorDefault, ColorDefault, 0},
	} {
		text, foreground, background, attributes := programScreen.CellGet(cell.x, cell.y)
		if text != cell.text || foreground != cell.foreground || background != cell.background || attributes != cell.attributes {
			t.Errorf("cell %d %d: %q %d %d %d, want %q %d %d %d", cell.x, cell.y, text, foreground, background, attributes, cell.text, cell.foreground, cell.background, cell.attributes)
		}
	}
	programScreen.ScreenClear()
	if text, _, _, _ := programScreen.CellGet(1, 1); text != "" {
		t.Errorf("cell after ScreenClear %q", text)
	}

	programScreen.EventKeyPost(int32(tcell.KeyRune), 'q', 0)
	programScreen.EventKeyPost(int32(tcell.KeyLeft), 0, int32(tcell.ModShift))
	programScreen.EventKeyPost(int32(tcell.KeyEsc), 0, 0)
	want := [][6]int32{
		{EventKindKey, int32(tcell.KeyRune), 'q', 0, 20, 5},
		{EventKindKey, int32(tcell.KeyLeft), 0, int32(tcell.ModShift), 20, 5},
		{EventKindKey, int32(tcell.KeyEsc), 0, 0, 20, 5},
		{EventKindNone, 0, 0, 0, 20, 5},
	}
	start := time.Now()
	for _, event := range want {
		kind, key, character, modifiers, columns, rows := programScreen.EventRead(10000)
		if got := [6]int32{kind, key, character, modifiers, columns, rows}; got != event {
			t.Errorf("event %v, want %v", got, event)
		}
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("the simulated screen waited %v", elapsed)
	}
	programScreen.ScreenClose()
	if kind, _, _, _, _, _ := programScreen.EventRead(-1); kind != EventKindScreenClosed {
		t.Errorf("kind after ScreenClose %d", kind)
	}
	if programScreen.EventKeyPost(int32(tcell.KeyRune), 'a', 0) {
		t.Error("a key was posted with no screen")
	}
}

// On a terminal, EventRead returns the key presses and resizes tcell
// delivers, skips the key releases, and gives up after its timeout.
func TestScreenTerminalEventRead(t *testing.T) {
	programScreen := &ProgramScreen{}
	screen, err := tcell.NewTerminfoScreenFromTty(vt.NewMockTerm(vt.MockOptSize{X: 30, Y: 8}))
	if err != nil {
		t.Fatal(err)
	}
	if opened, problem := programScreen.screenStart(screen, false); !opened {
		t.Fatalf("open: %s", problem)
	}
	defer programScreen.ScreenClose()
	for drained := false; !drained; {
		select {
		case <-screen.EventQ():
		case <-time.After(50 * time.Millisecond):
			drained = true
		}
	}
	screen.EventQ() <- tcell.NewEventKeyEx(tcell.KeyRune, "z", tcell.ModNone, false, tcell.KeyRune, 1)
	screen.EventQ() <- tcell.NewEventKey(tcell.KeyCtrlC, "", tcell.ModCtrl)
	screen.EventQ() <- tcell.NewEventResize(40, 12)
	want := [][6]int32{
		{EventKindKey, int32(tcell.KeyCtrlC), 0, int32(tcell.ModCtrl), 30, 8},
		{EventKindResize, 0, 0, 0, 40, 12},
	}
	for _, event := range want {
		kind, key, character, modifiers, columns, rows := programScreen.EventRead(1000)
		if got := [6]int32{kind, key, character, modifiers, columns, rows}; got != event {
			t.Errorf("event %v, want %v", got, event)
		}
	}
	start := time.Now()
	if kind, _, _, _, _, _ := programScreen.EventRead(30); kind != EventKindNone {
		t.Errorf("kind after the timeout %d", kind)
	}
	if elapsed := time.Since(start); elapsed < 30*time.Millisecond {
		t.Errorf("EventRead returned after %v, before its timeout", elapsed)
	}
}
