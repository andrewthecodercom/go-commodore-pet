package pet

import (
	"time"

	"go-6502-emulator/pkg/mos6502"
	"github.com/gdamore/tcell/v2"
)

const (
	cpuClockHz     = 1000000                  // 1 MHz
	frameRateHz    = 60                       // 60 Hz display refresh
	cyclesPerFrame = cpuClockHz / frameRateHz // ~16667 cycles per frame
)

// PET represents a Commodore PET 4032 machine.
type PET struct {
	CPU      *mos6502.CPU
	Bus      *Bus
	Display  *Display
	Keyboard *Keyboard
	running  bool
}

func New(romDir string) (*PET, error) {
	bus := NewBus()
	if err := bus.LoadROMs(romDir); err != nil {
		return nil, err
	}

	cpu := mos6502.NewCPU(bus)
	keyboard := NewKeyboard()

	// Wire PIA1 keyboard scanning:
	// Port A lower 4 bits select keyboard row via 74145 decoder
	// Port B reads keyboard columns (active low)
	bus.PIA1.InputB = func() byte {
		row := int(bus.PIA1.PortA() & 0x0F)
		if row > 9 {
			return 0xFF // no row selected
		}
		return keyboard.ReadColumns(row)
	}

	// PIA1 Port A input: bit 7 = diagnostic sense (high = normal boot)
	bus.PIA1.InputA = func() byte {
		return 0x80 // bit 7 high = no diagnostic connector
	}

	// PIA2: IEEE-488 stub - return all lines inactive
	bus.PIA2.InputA = func() byte { return 0xFF }
	bus.PIA2.InputB = func() byte { return 0xFF }

	pet := &PET{
		CPU:      cpu,
		Bus:      bus,
		Keyboard: keyboard,
	}

	return pet, nil
}

func (p *PET) Run() error {
	display, err := NewDisplay()
	if err != nil {
		return err
	}
	p.Display = display
	defer display.Fini()

	p.CPU.Reset()
	p.running = true

	// Key event channel
	keyChan := make(chan tcell.Event, 64)
	go func() {
		for {
			ev := display.PollEvent()
			if ev == nil {
				return
			}
			keyChan <- ev
		}
	}()

	ticker := time.NewTicker(time.Second / frameRateHz)
	defer ticker.Stop()

	for p.running {
		select {
		case <-ticker.C:
			p.processEvents(keyChan)
			p.runFrame()
			p.updateCursor()
			display.Render(p.Bus.VideoRAM[:])

		case ev := <-keyChan:
			p.handleEvent(ev)
		}
	}

	return nil
}

func (p *PET) runFrame() {
	// Trigger CRTC VSYNC at start of frame (connected to PIA1 CB1).
	// This sets the CB1 interrupt flag in PIA1.
	p.Bus.PIA1.TriggerCB1()

	for i := 0; i < cyclesPerFrame; i++ {
		p.CPU.Step()

		// Model the wired-OR IRQ line: assert IRQPending as long as
		// any interrupt source is active. The IRQ handler must acknowledge
		// the source (e.g., read PIA1 Port B to clear CB1 flag) before
		// the line deasserts. This matches real 6502 level-triggered behavior.
		viaIRQ := p.Bus.VIA.Tick()
		p.CPU.IRQPending = p.Bus.PIA1.IRQ() || viaIRQ

		if p.CPU.Halted {
			p.running = false
			return
		}
	}
}

func (p *PET) updateCursor() {
	// CRTC register 14 (R14) = cursor address high byte
	// CRTC register 15 (R15) = cursor address low byte
	cursorAddrHigh := p.Bus.crtcRegs[14]
	cursorAddrLow := p.Bus.crtcRegs[15]
	cursorAddr := (uint16(cursorAddrHigh) << 8) | uint16(cursorAddrLow)
	p.Display.SetCursor(cursorAddr)

	// CRTC register 10 (R10) controls cursor display
	// Bit 6 = cursor blink enable (0 = blink, 1 = no blink)
	// Bit 7 = cursor enable (0 = off, 1 = on)
	r10 := p.Bus.crtcRegs[10]
	cursorEnabled := r10&0x80 != 0
	p.Display.SetCursorEnabled(cursorEnabled)
}

func (p *PET) processEvents(ch <-chan tcell.Event) {
	for {
		select {
		case ev := <-ch:
			p.handleEvent(ev)
		default:
			return
		}
	}
}

func (p *PET) handleEvent(ev tcell.Event) {
	switch ev := ev.(type) {
	case *tcell.EventKey:
		if ev.Key() == tcell.KeyCtrlC {
			p.running = false
			return
		}
		// Press the key, then schedule a release after a short delay.
		// Terminal key events don't have press/release, so we simulate it.
		p.Keyboard.HandleKey(ev, true)
		go func() {
			time.Sleep(80 * time.Millisecond)
			p.Keyboard.HandleKey(ev, false)
		}()

	case *tcell.EventResize:
		p.Display.screen.Sync()
	}
}
