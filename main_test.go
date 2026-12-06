package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"go-6502-emulator/pkg/mos6502"
	"go-commodore-pet/pet"
	"github.com/gdamore/tcell/v2"
)

func setupPET(t *testing.T) (*mos6502.CPU, *pet.Bus, *pet.Keyboard) {
	t.Helper()
	home, _ := os.UserHomeDir()
	romDir := home + "/Documents/commodore_pet"

	bus := pet.NewBus()
	if err := bus.LoadROMs(romDir); err != nil {
		t.Fatalf("Failed to load ROMs: %v", err)
	}

	keyboard := pet.NewKeyboard()

	bus.PIA1.InputB = func() byte {
		row := int(bus.PIA1.PortA() & 0x0F)
		if row > 9 {
			return 0xFF
		}
		return keyboard.ReadColumns(row)
	}
	bus.PIA1.InputA = func() byte { return 0x80 }
	bus.PIA2.InputA = func() byte { return 0xFF }
	bus.PIA2.InputB = func() byte { return 0xFF }

	cpu := mos6502.NewCPU(bus)
	cpu.Reset()
	return cpu, bus, keyboard
}

func runCycles(cpu *mos6502.CPU, bus *pet.Bus, n int) {
	cycleInFrame := 0
	for i := 0; i < n; i++ {
		cpu.Step()

		// Level-triggered IRQ: reflect actual state of all interrupt sources
		viaIRQ := bus.VIA.Tick()
		piaIRQ := bus.PIA1.IRQ()
		cpu.IRQPending = piaIRQ || viaIRQ

		cycleInFrame++
		if cycleInFrame >= 16667 {
			// Trigger CRTC VSYNC at END of frame (CB1 on PIA1)
			bus.PIA1.TriggerCB1()
			cycleInFrame = 0
		}
	}
}

func TestBootToReady(t *testing.T) {
	cpu, bus, _ := setupPET(t)

	t.Logf("Reset vector: $%04X", cpu.PC)
	runCycles(cpu, bus, 2_000_000)
	t.Logf("PC after boot: $%04X", cpu.PC)

	// Debug: Print first 100 bytes of Video RAM
	t.Log("First 100 bytes of Video RAM:")
	for i := 0; i < 100; i++ {
		t.Logf("%02X ", bus.VideoRAM[i])
	}

	screenText := extractScreenText(bus.VideoRAM[:])
	t.Logf("Screen:\n%s", screenText)

	if !strings.Contains(screenText, "READY") {
		t.Error("Did not find READY prompt")
	}
}

func TestTraceIO(t *testing.T) {
	home, _ := os.UserHomeDir()
	romDir := home + "/Documents/commodore_pet"

	bus := pet.NewTracingBus(romDir)
	keyboard := pet.NewKeyboard()

	bus.Inner.PIA1.InputB = func() byte {
		row := int(bus.Inner.PIA1.PortA() & 0x0F)
		if row > 9 {
			return 0xFF
		}
		return keyboard.ReadColumns(row)
	}
	bus.Inner.PIA1.InputA = func() byte { return 0x80 }
	bus.Inner.PIA2.InputA = func() byte { return 0xFF }
	bus.Inner.PIA2.InputB = func() byte { return 0xFF }

	cpu := mos6502.NewCPU(bus)
	cpu.Reset()

	// Trace VIA writes during boot
	bus.Tracing = true
	bus.TraceStart = 0xE840
	bus.TraceEnd = 0xE84F

	viaRegNames := map[uint16]string{
		0xE840: "ORB", 0xE841: "ORA", 0xE842: "DDRB", 0xE843: "DDRA",
		0xE844: "T1CL", 0xE845: "T1CH", 0xE846: "T1LL", 0xE847: "T1LH",
		0xE848: "T2CL", 0xE849: "T2CH", 0xE84A: "SR", 0xE84B: "ACR",
		0xE84C: "PCR", 0xE84D: "IFR", 0xE84E: "IER", 0xE84F: "ORAnh",
	}

	bus.WriteCallback = func(addr uint16, data byte) {
		if name, ok := viaRegNames[addr]; ok {
			t.Logf("  VIA WRITE $%04X (%s) = $%02X  PC=$%04X", addr, name, data, cpu.PC)
		}
	}
	bus.ReadCallback = func(addr uint16, val byte) {
		if name, ok := viaRegNames[addr]; ok {
			if name == "IER" || name == "ACR" || name == "T1CH" || name == "T1CL" {
				t.Logf("  VIA READ  $%04X (%s) = $%02X  PC=$%04X", addr, name, val, cpu.PC)
			}
		}
	}

	// Boot
	for i := 0; i < 2_000_000; i++ {
		cpu.Step()
		if bus.Inner.VIA.Tick() {
			cpu.IRQPending = true
		}
	}

	t.Logf("After boot: %s", bus.Inner.VIA.DebugState())

	// I/O summary
	t.Logf("VIA writes during boot:")
	for addr, count := range bus.WriteCounts {
		name := viaRegNames[addr]
		t.Logf("  $%04X (%s): %d writes", addr, name, count)
	}
	t.Logf("VIA reads during boot:")
	for addr, count := range bus.ReadCounts {
		name := viaRegNames[addr]
		t.Logf("  $%04X (%s): %d reads", addr, name, count)
	}
}

func TestKeyboardInput(t *testing.T) {
	cpu, bus, keyboard := setupPET(t)

	// Boot
	runCycles(cpu, bus, 2_000_000)

	screenBefore := extractScreenText(bus.VideoRAM[:])
	t.Logf("Before keypress:\n%s", screenBefore)

	// Debug: Check keyboard matrix
	t.Logf("Keyboard matrix row 0 (should be 0xFF): %02X", keyboard.ReadColumns(0))

	// Press 'a' and run
	keyboard.HandleKey(tcell.NewEventKey(tcell.KeyRune, 'a', tcell.ModNone), true)
	t.Logf("After pressing 'a', keyboard matrix row 4: %02X", keyboard.ReadColumns(4))

	runCycles(cpu, bus, 16667*50) // 50 frames
	keyboard.HandleKey(tcell.NewEventKey(tcell.KeyRune, 'a', tcell.ModNone), false)

	// Press Enter
	keyboard.HandleKey(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), true)
	runCycles(cpu, bus, 16667*30)
	keyboard.HandleKey(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), false)
	runCycles(cpu, bus, 16667*20)

	screenAfter := extractScreenText(bus.VideoRAM[:])
	t.Logf("After keypress:\n%s", screenAfter)

	if screenBefore == screenAfter {
		t.Error("Screen did not change after keypress")
	}
	if !strings.Contains(screenAfter, "?SYNTAX ERROR") {
		t.Error("Expected BASIC to execute 'A' and report ?SYNTAX ERROR")
	}
}

func extractScreenText(vram []byte) string {
	var sb strings.Builder
	for row := 0; row < 25; row++ {
		for col := 0; col < 40; col++ {
			code := vram[row*40+col] & 0x7F
			sb.WriteByte(screenCodeToASCII(code))
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func screenCodeToASCII(code byte) byte {
	switch {
	case code == 0:
		return '@'
	case code >= 1 && code <= 26:
		return 'A' + code - 1
	case code == 27:
		return '['
	case code == 28:
		return '£'
	case code == 29:
		return ']'
	case code == 30:
		return '^' // approximate for up arrow
	case code == 31:
		return '<' // approximate for left arrow
	default:
		if code >= 32 && code <= 63 {
			return code
		}
		return '.'
	}
}

func init() {
	_ = fmt.Sprint()
}
