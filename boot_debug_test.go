package main

import (
	"os"
	"strings"
	"testing"

	"go-6502-emulator/pkg/mos6502"
	"go-commodore-pet/pet"
)

func TestBootNoVSYNC(t *testing.T) {
	home, _ := os.UserHomeDir()
	bus := pet.NewBus()
	bus.LoadROMs(home + "/Documents/commodore_pet")
	bus.PIA1.InputA = func() byte { return 0x80 }
	bus.PIA1.InputB = func() byte { return 0xFF }
	bus.PIA2.InputA = func() byte { return 0xFF }
	bus.PIA2.InputB = func() byte { return 0xFF }

	cpu := mos6502.NewCPU(bus)
	cpu.Reset()

	for i := 0; i < 2_000_000; i++ {
		cpu.Step()
		bus.VIA.Tick()
	}

	screen := extractScreenText(bus.VideoRAM[:])
	if strings.Contains(screen, "READY") {
		t.Log("PASS: Boot without VSYNC shows READY")
	} else {
		t.Log("FAIL: No READY without VSYNC")
	}
	t.Logf("PC: $%04X", cpu.PC)
}

func TestBootLevelTriggeredTrace(t *testing.T) {
	home, _ := os.UserHomeDir()
	bus := pet.NewBus()
	bus.LoadROMs(home + "/Documents/commodore_pet")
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

	irqCount := 0
	cycleInFrame := 0
	frameNum := 0
	logged := 0

	for i := 0; i < 2_000_000; i++ {
		if cycleInFrame == 0 {
			bus.PIA1.TriggerCB1()
			frameNum++
		}

		wasPending := cpu.IRQPending
		oldPC := cpu.PC
		oldStatus := cpu.Status

		cpu.Step()

		viaIRQ := bus.VIA.Tick()
		cpu.IRQPending = bus.PIA1.IRQ() || viaIRQ

		// Detect when HandleIRQ actually fires: PC jumped to kernal IRQ area
		// and we had IRQPending + I flag clear before the step
		if wasPending && (oldStatus&0x04 == 0) && cpu.PC != oldPC && cpu.PC != oldPC+1 &&
			cpu.PC != oldPC+2 && cpu.PC != oldPC+3 {
			irqCount++
			if logged < 20 {
				t.Logf("IRQ #%d at cycle %d (frame %d): PC $%04X→$%04X, I_flag_before=%v, PIA1.IRQ=%v",
					irqCount, i, frameNum, oldPC, cpu.PC,
					oldStatus&0x04 != 0, bus.PIA1.IRQ())
				logged++
			}
		}

		cycleInFrame++
		if cycleInFrame >= 16667 {
			cycleInFrame = 0
		}
	}

	screen := extractScreenText(bus.VideoRAM[:])
	t.Logf("Total IRQs: %d, Frames: %d", irqCount, frameNum)
	t.Logf("PC: $%04X", cpu.PC)
	t.Logf("Screen:\n%s", screen)

	if !strings.Contains(screen, "READY") {
		t.Error("No READY prompt")
	}
}
