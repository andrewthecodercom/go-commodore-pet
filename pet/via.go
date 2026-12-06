package pet

// VIA emulates a MOS 6522 Versatile Interface Adapter.
// On the PET, the VIA ($E840) provides timers and additional I/O.
// Timer 1 generates the 60Hz jiffy clock IRQ.
type VIA struct {
	portB, portA byte
	ddrB, ddrA   byte

	t1Counter uint16
	t1Latch   uint16
	t1Running bool

	t2Counter uint16
	t2LatchLo byte

	sr  byte // shift register
	acr byte // auxiliary control register
	pcr byte // peripheral control register
	ifr byte // interrupt flag register
	ier byte // interrupt enable register

	InputA func() byte
	InputB func() byte
}

func NewVIA() *VIA {
	return &VIA{
		InputA: func() byte { return 0xFF },
		InputB: func() byte { return 0xFF },
	}
}

// VIA register offsets
const (
	viaORB  = 0x0 // Port B
	viaORA  = 0x1 // Port A (with handshake)
	viaDDRB = 0x2
	viaDDRA = 0x3
	viaT1CL = 0x4 // Timer 1 Counter Low
	viaT1CH = 0x5 // Timer 1 Counter High
	viaT1LL = 0x6 // Timer 1 Latch Low
	viaT1LH = 0x7 // Timer 1 Latch High
	viaT2CL = 0x8 // Timer 2 Counter Low
	viaT2CH = 0x9 // Timer 2 Counter High
	viaSR   = 0xA // Shift Register
	viaACR  = 0xB // Auxiliary Control Register
	viaPCR  = 0xC // Peripheral Control Register
	viaIFR  = 0xD // Interrupt Flag Register
	viaIER  = 0xE // Interrupt Enable Register
	viaORAn = 0xF // Port A (no handshake)
)

// IFR/IER bit masks
const (
	viaIRQ_T1 = 0x40 // Timer 1
	viaIRQ_T2 = 0x20 // Timer 2
)

func (v *VIA) Read(offset uint16) byte {
	switch offset & 0x0F {
	case viaORB:
		ext := v.InputB()
		return (v.portB & v.ddrB) | (ext & ^v.ddrB)
	case viaORA:
		ext := v.InputA()
		return (v.portA & v.ddrA) | (ext & ^v.ddrA)
	case viaDDRB:
		return v.ddrB
	case viaDDRA:
		return v.ddrA
	case viaT1CL:
		v.ifr &= ^byte(viaIRQ_T1) // reading T1C-L clears T1 interrupt
		return byte(v.t1Counter)
	case viaT1CH:
		return byte(v.t1Counter >> 8)
	case viaT1LL:
		return byte(v.t1Latch)
	case viaT1LH:
		return byte(v.t1Latch >> 8)
	case viaT2CL:
		v.ifr &= ^byte(viaIRQ_T2)
		return byte(v.t2Counter)
	case viaT2CH:
		return byte(v.t2Counter >> 8)
	case viaSR:
		return v.sr
	case viaACR:
		return v.acr
	case viaPCR:
		return v.pcr
	case viaIFR:
		if v.ifr&v.ier&0x7F != 0 {
			return v.ifr | 0x80
		}
		return v.ifr & 0x7F
	case viaIER:
		return v.ier | 0x80
	case viaORAn:
		ext := v.InputA()
		return (v.portA & v.ddrA) | (ext & ^v.ddrA)
	}
	return 0xFF
}

func (v *VIA) Write(offset uint16, data byte) {
	switch offset & 0x0F {
	case viaORB:
		v.portB = data
	case viaORA:
		v.portA = data
	case viaDDRB:
		v.ddrB = data
	case viaDDRA:
		v.ddrA = data
	case viaT1CL, viaT1LL:
		v.t1Latch = (v.t1Latch & 0xFF00) | uint16(data)
	case viaT1CH:
		v.t1Latch = (v.t1Latch & 0x00FF) | (uint16(data) << 8)
		v.t1Counter = v.t1Latch
		v.ifr &= ^byte(viaIRQ_T1)
		v.t1Running = true
	case viaT1LH:
		v.t1Latch = (v.t1Latch & 0x00FF) | (uint16(data) << 8)
	case viaT2CL:
		v.t2LatchLo = data
	case viaT2CH:
		v.t2Counter = uint16(v.t2LatchLo) | (uint16(data) << 8)
		v.ifr &= ^byte(viaIRQ_T2)
	case viaSR:
		v.sr = data
	case viaACR:
		v.acr = data
	case viaPCR:
		v.pcr = data
	case viaIFR:
		// Writing 1 bits clears those flags
		v.ifr &= ^(data & 0x7F)
	case viaIER:
		if data&0x80 != 0 {
			// Set: enable the specified bits
			v.ier |= data & 0x7F
		} else {
			// Clear: disable the specified bits
			v.ier &= ^(data & 0x7F)
		}
	case viaORAn:
		v.portA = data
	}
}

// Tick advances the VIA by one CPU clock cycle.
// Returns true if an IRQ should be asserted.
func (v *VIA) Tick() bool {
	if v.t1Running {
		if v.t1Counter == 0 {
			v.ifr |= viaIRQ_T1
			if v.acr&0x40 != 0 {
				// Continuous mode: reload from latch
				v.t1Counter = v.t1Latch
			} else {
				// One-shot mode: stop
				v.t1Running = false
			}
		} else {
			v.t1Counter--
		}
	}

	return v.ifr&v.ier&0x7F != 0
}
