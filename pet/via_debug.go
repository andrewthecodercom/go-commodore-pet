package pet

import "fmt"

// DebugState returns a human-readable dump of VIA state.
func (v *VIA) DebugState() string {
	return fmt.Sprintf(
		"VIA: T1=%04X latch=%04X running=%v ACR=%02X IFR=%02X IER=%02X PortA=%02X PortB=%02X DDRA=%02X DDRB=%02X",
		v.t1Counter, v.t1Latch, v.t1Running,
		v.acr, v.ifr, v.ier,
		v.portA, v.portB, v.ddrA, v.ddrB,
	)
}

func (v *VIA) T1Counter() uint16 { return v.t1Counter }
func (v *VIA) T1Running() bool   { return v.t1Running }
func (v *VIA) IFR() byte         { return v.ifr }
func (v *VIA) IER() byte         { return v.ier }
