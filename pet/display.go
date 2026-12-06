package pet

import (
	"github.com/gdamore/tcell/v2"
)

const (
	ScreenCols = 40
	ScreenRows = 25
)

// Display renders the PET screen using tcell.
type Display struct {
	screen     tcell.Screen
	cursorRow  int
	cursorCol  int
	cursorOn   bool
	frameCount int
}

func NewDisplay() (*Display, error) {
	s, err := tcell.NewScreen()
	if err != nil {
		return nil, err
	}
	if err := s.Init(); err != nil {
		return nil, err
	}
	s.SetStyle(tcell.StyleDefault.
		Background(tcell.ColorBlack).
		Foreground(tcell.NewRGBColor(0x40, 0xFF, 0x40))) // green phosphor
	s.Clear()
	return &Display{screen: s}, nil
}

// Render draws the current video RAM contents to the terminal.
func (d *Display) Render(videoRAM []byte) {
	d.frameCount++
	cursorBlink := d.frameCount%30 < 15

	for row := 0; row < ScreenRows; row++ {
		for col := 0; col < ScreenCols; col++ {
			idx := row*ScreenCols + col
			code := videoRAM[idx]
			reverse := code&0x80 != 0
			ch := screenCodeToRune(code & 0x7F)

			style := tcell.StyleDefault.
				Background(tcell.ColorBlack).
				Foreground(tcell.NewRGBColor(0x40, 0xFF, 0x40))
			if reverse || (row == d.cursorRow && col == d.cursorCol && d.cursorOn && cursorBlink) {
				style = style.Reverse(true)
			}
			d.screen.SetContent(col, row, ch, nil, style)
		}
	}
	d.screen.Show()
}

// SetCursor sets the cursor position from CRTC address (0-999 for 40x25 display).
func (d *Display) SetCursor(address uint16) {
	d.cursorRow = int(address) / ScreenCols
	d.cursorCol = int(address) % ScreenCols
	if d.cursorRow >= ScreenRows {
		d.cursorRow = ScreenRows - 1
	}
	if d.cursorCol >= ScreenCols {
		d.cursorCol = ScreenCols - 1
	}
}

// SetCursorEnabled enables or disables the cursor.
func (d *Display) SetCursorEnabled(enabled bool) {
	d.cursorOn = enabled
}

func (d *Display) Fini() {
	d.screen.Fini()
}

func (d *Display) PollEvent() tcell.Event {
	return d.screen.PollEvent()
}

// screenCodeToRune converts a PET screen code (0-127) to a Unicode rune.
// Screen codes differ from PETSCII - this maps the standard character set.
func screenCodeToRune(code byte) rune {
	if code < 32 {
		// 0=@, 1-26=A-Z, 27=[, 28=£, 29=], 30=↑, 31=←
		switch {
		case code == 0:
			return '@'
		case code <= 26:
			return rune('A' + code - 1)
		case code == 27:
			return '['
		case code == 28:
			return '£'
		case code == 29:
			return ']'
		case code == 30:
			return '↑'
		case code == 31:
			return '←'
		}
	}
	if code < 64 {
		// 32-63: space and standard punctuation/digits (same as ASCII)
		return rune(code)
	}
	// 64-127: PETSCII graphics characters - approximate with Unicode block elements
	return petGraphics[code-64]
}

// petGraphics maps screen codes 64-127 to Unicode approximations.
// These are the PET graphic character set symbols.
var petGraphics = [64]rune{
	'─', // 64: horizontal line
	'┃', // 65: vertical line (left)
	'╮', // 66
	'╰', // 67
	'╯', // 68
	'╭', // 69 (was ╱ but using box)
	'╲', // 70
	'╱', // 71
	'╳', // 72
	'●', // 73: circle
	'●', // 74
	'╭', // 75
	'╰', // 76
	'♠', // 77: spade
	'♥', // 78: heart
	'╭', // 79
	'╰', // 80
	'●', // 81
	'┃', // 82
	'π', // 83: pi
	'◥', // 84
	'▁', // 85
	'▎', // 86
	'╲', // 87
	'╱', // 88
	'▃', // 89
	'▖', // 90
	'▝', // 91
	'▘', // 92
	'▂', // 93
	'▗', // 94
	'┼', // 95
	'♣', // 96: club
	'▌', // 97
	'▄', // 98
	'▔', // 99
	'▁', // 100
	'▎', // 101
	'▒', // 102: checker
	'▕', // 103
	'▒', // 104
	'◤', // 105
	'▕', // 106
	'├', // 107
	'▗', // 108
	'└', // 109
	'┐', // 110
	'▂', // 111
	'┌', // 112
	'┴', // 113
	'┬', // 114
	'┤', // 115
	'▎', // 116
	'▍', // 117
	'▃', // 118
	'▖', // 119
	'▝', // 120
	'┘', // 121
	'▘', // 122
	'▚', // 123
	'♦', // 124: diamond
	'┘', // 125
	'π', // 126
	'◥', // 127
}
