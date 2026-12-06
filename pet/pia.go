package pet

// PIA emulates a MOS 6520/6821 Peripheral Interface Adapter.
// The PET uses two PIAs:
//   - PIA1 ($E810): keyboard scanning, CRTC VSYNC interrupt (CB1)
//   - PIA2 ($E820): IEEE-488 bus interface
//
// Control register bits:
//
//	Bit 0: Cx1 interrupt enable (1 = enabled)
//	Bit 1: Cx1 active edge (0 = falling, 1 = rising)
//	Bit 2: DDR/Data select (0 = DDR, 1 = data register)
//	Bits 3-5: Cx2 control
//	Bit 6: IRQx2 flag (Cx2 interrupt, read-only)
//	Bit 7: IRQx1 flag (Cx1 interrupt, read-only)
type PIA struct {
	portA, portB byte // output registers
	ddrA, ddrB   byte // data direction registers
	cra, crb     byte // control registers (bits 0-5 writable, bits 6-7 flags)
	irqA1        bool // CA1 interrupt flag (CRA bit 7)
	irqB1        bool // CB1 interrupt flag (CRB bit 7)

	// External input callbacks for port pins configured as inputs
	InputA func() byte
	InputB func() byte
}

func NewPIA() *PIA {
	return &PIA{
		InputA: func() byte { return 0xFF },
		InputB: func() byte { return 0xFF },
	}
}

func (p *PIA) Read(offset uint16) byte {
	switch offset & 0x03 {
	case 0: // Port A data / DDR A
		if p.cra&0x04 == 0 {
			return p.ddrA
		}
		// Reading Port A data clears CA1 interrupt flag
		p.irqA1 = false
		ext := p.InputA()
		return (p.portA & p.ddrA) | (ext & ^p.ddrA)

	case 1: // Control Register A
		val := p.cra & 0x3F
		if p.irqA1 {
			val |= 0x80 // bit 7: IRQA1 flag
		}
		return val

	case 2: // Port B data / DDR B
		if p.crb&0x04 == 0 {
			return p.ddrB
		}
		// Reading Port B data clears CB1 interrupt flag
		p.irqB1 = false
		ext := p.InputB()
		return (p.portB & p.ddrB) | (ext & ^p.ddrB)

	case 3: // Control Register B
		val := p.crb & 0x3F
		if p.irqB1 {
			val |= 0x80 // bit 7: IRQB1 flag
		}
		return val
	}
	return 0xFF
}

func (p *PIA) Write(offset uint16, data byte) {
	switch offset & 0x03 {
	case 0: // Port A data / DDR A
		if p.cra&0x04 == 0 {
			p.ddrA = data
		} else {
			p.portA = data
		}
	case 1: // Control Register A (only bits 0-5 writable)
		p.cra = (p.cra & 0xC0) | (data & 0x3F)
	case 2: // Port B data / DDR B
		if p.crb&0x04 == 0 {
			p.ddrB = data
		} else {
			p.portB = data
		}
	case 3: // Control Register B (only bits 0-5 writable)
		p.crb = (p.crb & 0xC0) | (data & 0x3F)
	}
}

// TriggerCA1 simulates an edge on the CA1 input.
// Sets the IRQA1 flag (CRA bit 7).
func (p *PIA) TriggerCA1() {
	p.irqA1 = true
}

// TriggerCB1 simulates an edge on the CB1 input.
// On PIA1, this is the CRTC VSYNC signal.
// Sets the IRQB1 flag (CRB bit 7).
func (p *PIA) TriggerCB1() {
	p.irqB1 = true
}

// IRQ returns true if the PIA is asserting an interrupt.
// An IRQ is generated when an interrupt flag is set and its enable bit is set.
func (p *PIA) IRQ() bool {
	if p.irqA1 && (p.cra&0x01 != 0) {
		return true
	}
	if p.irqB1 && (p.crb&0x01 != 0) {
		return true
	}
	return false
}

// PortA returns the current output value of Port A.
func (p *PIA) PortA() byte {
	return p.portA
}
