package pet

import (
	"fmt"
	"os"
)

// Bus implements the core.Bus interface for the Commodore PET 4032.
//
// Memory map:
//
//	$0000-$7FFF  32K RAM
//	$8000-$83FF  Video RAM (40×25 = 1000 bytes used)
//	$8400-$8FFF  Video RAM mirrors / unused
//	$9000-$AFFF  Unused (expansion)
//	$B000-$BFFF  BASIC ROM part 1
//	$C000-$CFFF  BASIC ROM part 2
//	$D000-$DFFF  BASIC ROM part 3
//	$E000-$E7FF  Editor ROM
//	$E800-$E80F  CRTC (6545) - minimal stub
//	$E810-$E81F  PIA1 (keyboard, cassette, diagnostics)
//	$E820-$E82F  PIA2 (IEEE-488)
//	$E840-$E84F  VIA (timers, user port)
//	$E850-$EFFF  Unused I/O space
//	$F000-$FFFF  Kernal ROM
type Bus struct {
	RAM      [0x8000]byte // 32K main RAM
	VideoRAM [0x0400]byte // 1K video RAM

	basicB [0x1000]byte // $B000
	basicC [0x1000]byte // $C000
	basicD [0x1000]byte // $D000
	editor [0x0800]byte // $E000
	kernal [0x1000]byte // $F000

	PIA1 *PIA // keyboard
	PIA2 *PIA // IEEE-488
	VIA  *VIA // timers

	// CRTC registers (minimal stub)
	crtcAddrReg byte
	crtcRegs    [18]byte
}

func NewBus() *Bus {
	b := &Bus{
		PIA1: NewPIA(),
		PIA2: NewPIA(),
		VIA:  NewVIA(),
	}
	return b
}

func (b *Bus) LoadROMs(romDir string) error {
	roms := []struct {
		name string
		dest []byte
	}{
		{"basic-4-b000.901465-19.bin", b.basicB[:]},
		{"basic-4-c000.901465-20.bin", b.basicC[:]},
		{"basic-4-d000.901465-21.bin", b.basicD[:]},
		{"edit-4-40-n-60Hz.901499-01.bin", b.editor[:]},
		{"kernal-4.901465-22.bin", b.kernal[:]},
	}

	for _, r := range roms {
		path := romDir + "/" + r.name
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("loading %s: %w", r.name, err)
		}
		if len(data) != len(r.dest) {
			return fmt.Errorf("%s: expected %d bytes, got %d", r.name, len(r.dest), len(data))
		}
		copy(r.dest, data)
	}

	return nil
}

func (b *Bus) Read(addr uint16) byte {
	switch {
	case addr < 0x8000:
		return b.RAM[addr]
	case addr < 0x8400:
		return b.VideoRAM[addr-0x8000]
	case addr < 0xB000:
		// Unmapped: expansion area, return high impedance
		return 0xFF
	case addr < 0xC000:
		return b.basicB[addr-0xB000]
	case addr < 0xD000:
		return b.basicC[addr-0xC000]
	case addr < 0xE000:
		return b.basicD[addr-0xD000]
	case addr < 0xE800:
		return b.editor[addr-0xE000]
	case addr < 0xE810:
		// CRTC read
		if addr&0x01 == 0 {
			return b.crtcAddrReg
		}
		if b.crtcAddrReg < 18 {
			return b.crtcRegs[b.crtcAddrReg]
		}
		return 0
	case addr < 0xE820:
		return b.PIA1.Read(addr - 0xE810)
	case addr < 0xE840:
		return b.PIA2.Read(addr - 0xE820)
	case addr < 0xE850:
		return b.VIA.Read(addr - 0xE840)
	case addr < 0xF000:
		return 0xFF
	default:
		return b.kernal[addr-0xF000]
	}
}

func (b *Bus) Write(addr uint16, data byte) {
	switch {
	case addr < 0x8000:
		b.RAM[addr] = data
	case addr < 0x8400:
		b.VideoRAM[addr-0x8000] = data
	case addr < 0xE800:
		// ROM area: writes ignored
	case addr < 0xE810:
		// CRTC write
		if addr&0x01 == 0 {
			b.crtcAddrReg = data
		} else if b.crtcAddrReg < 18 {
			b.crtcRegs[b.crtcAddrReg] = data
		}
	case addr < 0xE820:
		b.PIA1.Write(addr-0xE810, data)
	case addr < 0xE840:
		b.PIA2.Write(addr-0xE820, data)
	case addr < 0xE850:
		b.VIA.Write(addr-0xE840, data)
	default:
		// ROM area: writes ignored
	}
}
