package pet

import (
	"sync"

	"github.com/gdamore/tcell/v2"
)

// Keyboard emulates the PET 4032 graphics (normal) keyboard matrix
// matching the edit-4-40-n-60Hz Editor ROM ($E73F-$E78E lookup table).
// The PET uses a 10×8 matrix scanned via PIA1.
// PIA1 Port A lower 4 bits select a row (through a 74145 BCD decoder).
// PIA1 Port B reads the column state (active low = key pressed).
type Keyboard struct {
	mu     sync.Mutex
	matrix [10]byte // column state per row, 0xFF = no keys pressed
}

func NewKeyboard() *Keyboard {
	k := &Keyboard{}
	for i := range k.matrix {
		k.matrix[i] = 0xFF
	}
	return k
}

// ReadColumns returns the column state for the given row (0-9).
// Returns 0xFF if row is out of range.
func (k *Keyboard) ReadColumns(row int) byte {
	k.mu.Lock()
	defer k.mu.Unlock()
	if row < 0 || row > 9 {
		return 0xFF
	}
	return k.matrix[row]
}

// HandleKey processes a tcell key event and updates the matrix.
func (k *Keyboard) HandleKey(ev *tcell.EventKey, pressed bool) {
	row, col, isShifted := k.mapKey(ev)
	if row < 0 {
		return
	}

	k.mu.Lock()
	defer k.mu.Unlock()

	if pressed {
		k.matrix[row] &= ^byte(1 << uint(col)) // set bit low = pressed
		if isShifted {
			k.matrix[8] &= ^byte(1 << 0) // left shift (row 8, col 0)
		}
	} else {
		k.matrix[row] |= 1 << uint(col) // set bit high = released
		if isShifted {
			k.matrix[8] |= 1 << 0 // release left shift
		}
	}
}

// ReleaseAll releases all keys.
func (k *Keyboard) ReleaseAll() {
	k.mu.Lock()
	defer k.mu.Unlock()
	for i := range k.matrix {
		k.matrix[i] = 0xFF
	}
}

// mapKey maps a tcell key event to (row, col, needsShift).
// Returns row=-1 if unmapped.
//
// PET 4032 graphics/normal keyboard matrix (active low, edit-4-40-n-60Hz):
//
//	        Col0     Col1     Col2     Col3     Col4     Col5     Col6     Col7
//	Row0:   !        #        %        &        (        _        HOME     RIGHT
//	Row1:   "        $        '        \        )        TAB      DOWN     DEL
//	Row2:   Q        E        T        U        O        ^        7        9
//	Row3:   W        R        Y        I        P        ---      8        /
//	Row4:   A        D        G        J        L        ---      4        6
//	Row5:   S        F        H        K        :        ---      5        *
//	Row6:   Z        C        B        M        ;        RETURN   1        3
//	Row7:   X        V        N        ,        ?        ---      2        +
//	Row8:   LSHIFT   @        ]        ---      >        RSHIFT   0        -
//	Row9:   RVS      [        SPACE    <        STOP     RPT      .        =
func (k *Keyboard) mapKey(ev *tcell.EventKey) (row, col int, shifted bool) {
	// Handle special keys first
	switch ev.Key() {
	case tcell.KeyEnter:
		return 6, 5, false
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		return 1, 7, false
	case tcell.KeyEscape:
		return 9, 4, false // RUN/STOP
	case tcell.KeyTab:
		return 1, 5, false
	case tcell.KeyRight:
		return 0, 7, false
	case tcell.KeyLeft: // shift + right cursor
		return 0, 7, true
	case tcell.KeyDown:
		return 1, 6, false
	case tcell.KeyUp: // shift + down cursor
		return 1, 6, true
	case tcell.KeyHome:
		return 0, 6, false
	case tcell.KeyRune:
		return k.mapRune(ev.Rune())
	}
	return -1, -1, false
}

func (k *Keyboard) mapRune(r rune) (row, col int, shifted bool) {
	switch r {
	// Row 0: ! # % & ( _
	case '!':
		return 0, 0, false
	case '#':
		return 0, 1, false
	case '%':
		return 0, 2, false
	case '&':
		return 0, 3, false
	case '(':
		return 0, 4, false
	case '_':
		return 0, 5, false

	// Row 1: " $ ' \ )
	case '"':
		return 1, 0, false
	case '$':
		return 1, 1, false
	case '\'':
		return 1, 2, false
	case '\\':
		return 1, 3, false
	case ')':
		return 1, 4, false

	// Row 2: Q E T U O ^ 7 9
	case 'q', 'Q':
		return 2, 0, false
	case 'e', 'E':
		return 2, 1, false
	case 't', 'T':
		return 2, 2, false
	case 'u', 'U':
		return 2, 3, false
	case 'o', 'O':
		return 2, 4, false
	case '^':
		return 2, 5, false
	case '7':
		return 2, 6, false
	case '9':
		return 2, 7, false

	// Row 3: W R Y I P 8 /
	case 'w', 'W':
		return 3, 0, false
	case 'r', 'R':
		return 3, 1, false
	case 'y', 'Y':
		return 3, 2, false
	case 'i', 'I':
		return 3, 3, false
	case 'p', 'P':
		return 3, 4, false
	case '8':
		return 3, 6, false
	case '/':
		return 3, 7, false

	// Row 4: A D G J L 4 6
	case 'a', 'A':
		return 4, 0, false
	case 'd', 'D':
		return 4, 1, false
	case 'g', 'G':
		return 4, 2, false
	case 'j', 'J':
		return 4, 3, false
	case 'l', 'L':
		return 4, 4, false
	case '4':
		return 4, 6, false
	case '6':
		return 4, 7, false

	// Row 5: S F H K : 5 *
	case 's', 'S':
		return 5, 0, false
	case 'f', 'F':
		return 5, 1, false
	case 'h', 'H':
		return 5, 2, false
	case 'k', 'K':
		return 5, 3, false
	case ':':
		return 5, 4, false
	case '5':
		return 5, 6, false
	case '*':
		return 5, 7, false

	// Row 6: Z C B M ; 1 3
	case 'z', 'Z':
		return 6, 0, false
	case 'c', 'C':
		return 6, 1, false
	case 'b', 'B':
		return 6, 2, false
	case 'm', 'M':
		return 6, 3, false
	case ';':
		return 6, 4, false
	case '1':
		return 6, 6, false
	case '3':
		return 6, 7, false

	// Row 7: X V N , ? 2 +
	case 'x', 'X':
		return 7, 0, false
	case 'v', 'V':
		return 7, 1, false
	case 'n', 'N':
		return 7, 2, false
	case ',':
		return 7, 3, false
	case '?':
		return 7, 4, false
	case '2':
		return 7, 6, false
	case '+':
		return 7, 7, false

	// Row 8: @ ] > 0 -
	case '@':
		return 8, 1, false
	case ']':
		return 8, 2, false
	case '>':
		return 8, 4, false
	case '0':
		return 8, 6, false
	case '-':
		return 8, 7, false

	// Row 9: [ SPACE < . =
	case '[':
		return 9, 1, false
	case ' ':
		return 9, 2, false
	case '<':
		return 9, 3, false
	case '.':
		return 9, 6, false
	case '=':
		return 9, 7, false
	}

	return -1, -1, false
}
