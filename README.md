# go-commodore-pet

A Commodore PET 4032 emulator written in Go, running in the terminal with green-phosphor styling via [`tcell/v2`](https://github.com/gdamore/tcell) and powered by [`go-6502-emulator`](https://github.com/andrewthecodercom/go-6502-emulator).

## Emulated Specifications

| Component | Details |
| --- | --- |
| **CPU** | MOS 6502 (NMOS) clocked at 1 MHz (16,667 cycles/frame at 60 Hz) |
| **RAM** | 32 KB main RAM (`$0000–$7FFF`) |
| **Video** | 40×25 character display, 1 KB Video RAM (`$8000–$83FF`), green phosphor terminal renderer with PETSCII graphics approximations and reverse video |
| **CRTC** | MOS 6545 minimal stub (`$E800–$E80F`) for cursor address (`R14`/`R15`) and cursor blink/enable (`R10`) |
| **PIA1** | MOS 6520/6821 (`$E810–$E81F`) — 10×8 graphics keyboard matrix scanning + 60 Hz CRTC VSYNC interrupt on CB1 |
| **PIA2** | MOS 6520/6821 (`$E820–$E82F`) — IEEE-488 stub |
| **VIA** | MOS 6522 (`$E840–$E84F`) — Timer 1 / Timer 2, shift register, and interrupt flags |
| **ROM** | Commodore BASIC 4.0, 40-column 60 Hz normal/graphics Editor ROM, Kernal 4 |

### Memory Map

```text
$0000–$7FFF   32 KB Main RAM
$8000–$83FF   1 KB Video RAM (40×25 = 1000 bytes used)
$8400–$AFFF   Unused / Expansion
$B000–$BFFF   BASIC 4.0 ROM (part 1)
$C000–$CFFF   BASIC 4.0 ROM (part 2)
$D000–$DFFF   BASIC 4.0 ROM (part 3)
$E000–$E7FF   Editor ROM (40-column, 60 Hz, normal/graphics keyboard)
$E800–$E80F   CRTC (6545)
$E810–$E81F   PIA1 (Keyboard, VSYNC IRQ, diagnostics)
$E820–$E82F   PIA2 (IEEE-488 stub)
$E840–$E84F   VIA (6522 timers & I/O)
$F000–$FFFF   Kernal 4 ROM
```

## Prerequisites

- **Go 1.25+**
- **`go-6502-emulator`** checked out as a sibling directory (referenced via `replace` in `go.mod`)
- **Commodore PET 4032 ROM files** (not included in this repository):
  - `basic-4-b000.901465-19.bin` (4 KB)
  - `basic-4-c000.901465-20.bin` (4 KB)
  - `basic-4-d000.901465-21.bin` (4 KB)
  - `edit-4-40-n-60Hz.901499-01.bin` (2 KB)
  - `kernal-4.901465-22.bin` (4 KB)

Place the ROM files in `~/Documents/commodore_pet` (default) or point `PET_ROM_DIR` to the directory containing them.

## Building and Running

Clone both repositories side by side:

```bash
git clone https://github.com/andrewthecodercom/go-6502-emulator.git
git clone https://github.com/andrewthecodercom/go-commodore-pet.git
cd go-commodore-pet
```

Run directly:

```bash
go run .
```

Or specify a custom ROM directory:

```bash
PET_ROM_DIR=/path/to/pet-roms go run .
```

Build a binary:

```bash
go build -o pet-emu .
./pet-emu
```

## Controls

| Key | PET Function |
| --- | --- |
| `Ctrl+C` | Exit emulator |
| `Esc` | RUN/STOP |
| `Enter` | RETURN |
| `Backspace` | DEL |
| `Home` | HOME |
| `Arrow keys` | Cursor movement |

## Testing

```bash
go test -v ./...
```

The test suite boots the PET 4032 ROMs to the `READY.` prompt, verifies 60 Hz level-triggered VSYNC interrupts, traces VIA I/O, and exercises keyboard input into BASIC 4.0.
