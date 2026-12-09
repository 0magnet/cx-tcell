// Package cxtcell binds github.com/gdamore/tcell/v3 for CX as the library
// tcell, sys/tcell. A CX program draws on one process wide screen, the
// terminal of the process or a simulated one, and reads its keys. Library
// registers it with a cx built by cx.MainWithLibraries of skycoin-cx.
package cxtcell

import (
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"github.com/gdamore/tcell/v3/vt"
)

// The kinds of event EventRead returns.
const (
	EventKindNone         int32 = 0 // the timeout passed with no event
	EventKindKey          int32 = 1
	EventKindResize       int32 = 2
	EventKindScreenClosed int32 = 3 // no screen is open, or the terminal went away
)

// The colors of CellSet, CellGet and TextSet. A color from 0 to 0xFFFFFF is
// that RGB value, and ColorPaletteFirst plus n is color n of the 256 of the
// terminal palette, so 0x100000E is the aqua of tcell.
const (
	ColorDefault      int32 = -1
	ColorPaletteFirst int32 = 0x1000000
	ColorPaletteLast  int32 = ColorPaletteFirst + 255
)

// The attributes of CellSet and TextSet, added together. They are the
// Style constants of the terminal library, with StrikeThrough after them.
const (
	AttributeBold          int32 = 1
	AttributeDim           int32 = 2
	AttributeItalic        int32 = 4
	AttributeUnderline     int32 = 8
	AttributeBlink         int32 = 16
	AttributeReverse       int32 = 32
	AttributeStrikeThrough int32 = 64
)

// ScreenSimulatedColorCount is the color count of a simulated terminal, so
// an RGB color reads back unchanged.
const ScreenSimulatedColorCount = 1 << 24

// belongs to the process, as the terminal of the terminal library does.
var screenOpened tcell.Screen

var screenSimulated bool

// EventKeyPost queued, which EventRead returns before the keys of the terminal.
var screenKeysPosted []*tcell.EventKey

// ScreenOpen opens the terminal of the process as the screen and reports
// success, with the problem when it fails.
func ScreenOpen() (bool, string) {
	if screenOpened != nil {
		return false, "a tcell screen is already open"
	}
	screen, err := screenTerminalNew()
	if err != nil {
		return false, err.Error()
	}
	return screenStart(screen, false)
}

// ScreenOpenSimulated opens a simulated terminal of columns by rows with 2^24
// colors as the screen. Nothing reaches the terminal of the process, and
// EventRead returns only the keys EventKeyPost queues and never waits.
func ScreenOpenSimulated(columns int32, rows int32) (bool, string) {
	if screenOpened != nil {
		return false, "a tcell screen is already open"
	}
	if columns <= 0 || rows <= 0 {
		return false, "a simulated screen needs a positive size"
	}
	terminal := vt.NewMockTerm(vt.MockOptSize{X: vt.Col(columns), Y: vt.Row(rows)}, vt.MockOptColors(ScreenSimulatedColorCount))
	screen, err := tcell.NewTerminfoScreenFromTty(terminal)
	if err != nil {
		return false, err.Error()
	}
	return screenStart(screen, true)
}

func screenStart(screen tcell.Screen, simulated bool) (bool, string) {
	if err := screen.Init(); err != nil {
		return false, err.Error()
	}
	screenOpened, screenSimulated, screenKeysPosted = screen, simulated, nil
	return true, ""
}

// ScreenClose gives the terminal back as it was. It does nothing when no
// screen is open, so cx calls it after every run as the LibraryRunEnd.
func ScreenClose() {
	if screenOpened == nil {
		return
	}
	screenOpened.Fini()
	screenOpened, screenSimulated, screenKeysPosted = nil, false, nil
}

// ScreenSizeGet returns the columns and rows of the screen, 0 and 0 when
// none is open.
func ScreenSizeGet() (int32, int32) {
	if screenOpened == nil {
		return 0, 0
	}
	columns, rows := screenOpened.Size()
	return int32(columns), int32(rows)
}

// ScreenClear blanks every cell. The terminal changes at the next ScreenShow.
func ScreenClear() {
	if screenOpened != nil {
		screenOpened.Clear()
	}
}

// ScreenShow writes the cells that changed to the terminal, and under js/wasm
// lets the page paint them before the program goes on.
func ScreenShow() {
	if screenOpened != nil {
		screenOpened.Show()
		screenPaintYield()
	}
}

// ScreenRedraw writes every cell to the terminal again, as after a resize
// or when something else wrote to it.
func ScreenRedraw() {
	if screenOpened != nil {
		screenOpened.Sync()
	}
}

// CursorHide hides the cursor.
func CursorHide() {
	if screenOpened != nil {
		screenOpened.HideCursor()
	}
}

// CellSet puts the first character of text, a grapheme cluster, at column x
// and row y, counted from 0, and a space when text is empty.
func CellSet(x int32, y int32, text string, foreground int32, background int32, attributes int32) {
	if screenOpened == nil {
		return
	}
	if text == "" {
		text = " "
	}
	screenOpened.Put(int(x), int(y), text, styleOf(foreground, background, attributes))
}

// TextSet puts text from column x on row y, one cell per character and two
// for a wide one, up to the right edge, and returns the columns it used.
func TextSet(x int32, y int32, text string, foreground int32, background int32, attributes int32) int32 {
	if screenOpened == nil {
		return 0
	}
	style := styleOf(foreground, background, attributes)
	column := int(x)
	for text != "" {
		var width int
		text, width = screenOpened.Put(column, int(y), text, style)
		if width == 0 {
			break
		}
		column += width
	}
	return int32(column) - x
}

// CellGet returns the character and the style at column x and row y as the
// next ScreenShow shows them, "" for a blank cell or one outside the screen.
func CellGet(x int32, y int32) (string, int32, int32, int32) {
	if screenOpened == nil {
		return "", ColorDefault, ColorDefault, 0
	}
	text, style, _ := screenOpened.Get(int(x), int(y))
	if text == " " {
		text = ""
	}
	return text, colorCodeOf(style.GetForeground()), colorCodeOf(style.GetBackground()), attributesOf(style)
}

// EventKeyPost queues a key press as if the terminal had sent it, key a
// tcell.Key, character the rune of tcell.KeyRune and modifiers a
// tcell.ModMask. It reports false when no screen is open.
func EventKeyPost(key int32, character int32, modifiers int32) bool {
	if screenOpened == nil {
		return false
	}
	text := ""
	if tcell.Key(key) == tcell.KeyRune {
		text = string(character)
	}
	screenKeysPosted = append(screenKeysPosted, tcell.NewEventKeyEx(tcell.Key(key), text, tcell.ModMask(modifiers), true, tcell.Key(key), 1))
	return true
}

// EventRead waits up to timeoutMilliseconds for a key press or a resize,
// forever when it is negative. It returns the kind, then for a key its
// tcell.Key, its rune when the key is tcell.KeyRune and its tcell.ModMask,
// and the size of the screen. A simulated screen never waits.
func EventRead(timeoutMilliseconds int32) (kind int32, key int32, character int32, modifiers int32, columns int32, rows int32) {
	if screenOpened == nil {
		return EventKindScreenClosed, 0, 0, 0, 0, 0
	}
	if len(screenKeysPosted) > 0 {
		event := screenKeysPosted[0]
		screenKeysPosted = screenKeysPosted[1:]
		return eventKeyRead(event)
	}
	if screenSimulated {
		columns, rows = ScreenSizeGet()
		return EventKindNone, 0, 0, 0, columns, rows
	}
	var timeoutExpiry <-chan time.Time
	if timeoutMilliseconds >= 0 {
		timer := time.NewTimer(time.Duration(timeoutMilliseconds) * time.Millisecond)
		defer timer.Stop()
		timeoutExpiry = timer.C
	}
	for {
		select {
		case event, open := <-screenOpened.EventQ():
			if !open {
				return EventKindScreenClosed, 0, 0, 0, 0, 0
			}
			switch event := event.(type) {
			case *tcell.EventKey:
				if event.Pressed() {
					return eventKeyRead(event)
				}
			case *tcell.EventResize:
				width, height := event.Size()
				return EventKindResize, 0, 0, 0, int32(width), int32(height)
			}
		case <-timeoutExpiry:
			columns, rows = ScreenSizeGet()
			return EventKindNone, 0, 0, 0, columns, rows
		}
	}
}

func eventKeyRead(event *tcell.EventKey) (int32, int32, int32, int32, int32, int32) {
	character := int32(0)
	if event.Key() == tcell.KeyRune {
		for _, first := range event.Str() {
			character = first
			break
		}
	}
	columns, rows := ScreenSizeGet()
	return EventKindKey, int32(event.Key()), character, int32(event.Modifiers()), columns, rows
}

func styleOf(foreground int32, background int32, attributes int32) tcell.Style {
	style := tcell.StyleDefault.Foreground(colorOf(foreground)).Background(colorOf(background))
	style = style.Bold(attributes&AttributeBold != 0).Dim(attributes&AttributeDim != 0).Italic(attributes&AttributeItalic != 0)
	style = style.Blink(attributes&AttributeBlink != 0).Reverse(attributes&AttributeReverse != 0).StrikeThrough(attributes&AttributeStrikeThrough != 0)
	if attributes&AttributeUnderline != 0 {
		style = style.Underline(true)
	}
	return style
}

func colorOf(code int32) color.Color {
	switch {
	case code >= 0 && code <= 0xFFFFFF:
		return color.NewHexColor(code)
	case code >= ColorPaletteFirst && code <= ColorPaletteLast:
		return color.PaletteColor(int(code - ColorPaletteFirst))
	}
	return color.Default
}

func colorCodeOf(screenColor color.Color) int32 {
	switch {
	case !screenColor.Valid():
		return ColorDefault
	case screenColor.IsRGB():
		return screenColor.Hex()
	}
	return ColorPaletteFirst + int32(screenColor&0xFF)
}

func attributesOf(style tcell.Style) int32 {
	attributes := int32(0)
	for _, attribute := range [...]struct {
		attributeSet  bool
		attributeCode int32
	}{
		{style.HasBold(), AttributeBold}, {style.HasDim(), AttributeDim}, {style.HasItalic(), AttributeItalic},
		{style.HasUnderline(), AttributeUnderline}, {style.HasBlink(), AttributeBlink}, {style.HasReverse(), AttributeReverse},
		{style.HasStrikeThrough(), AttributeStrikeThrough},
	} {
		if attribute.attributeSet {
			attributes |= attribute.attributeCode
		}
	}
	return attributes
}
