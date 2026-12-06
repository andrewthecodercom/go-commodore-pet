package pet

// TracingBus wraps Bus and records I/O access patterns for debugging.
type TracingBus struct {
	Inner      *Bus
	Tracing    bool
	TraceStart uint16
	TraceEnd   uint16

	ReadCounts    map[uint16]int
	WriteCounts   map[uint16]int
	WriteCallback func(addr uint16, data byte)
	ReadCallback  func(addr uint16, val byte)
}

func NewTracingBus(romDir string) *TracingBus {
	bus := NewBus()
	if err := bus.LoadROMs(romDir); err != nil {
		panic(err)
	}
	return &TracingBus{
		Inner:       bus,
		ReadCounts:  make(map[uint16]int),
		WriteCounts: make(map[uint16]int),
	}
}

func (t *TracingBus) Read(addr uint16) byte {
	val := t.Inner.Read(addr)
	if t.Tracing && addr >= t.TraceStart && addr <= t.TraceEnd {
		t.ReadCounts[addr]++
		if t.ReadCallback != nil {
			t.ReadCallback(addr, val)
		}
	}
	return val
}

func (t *TracingBus) Write(addr uint16, data byte) {
	if t.Tracing && addr >= t.TraceStart && addr <= t.TraceEnd {
		t.WriteCounts[addr]++
		if t.WriteCallback != nil {
			t.WriteCallback(addr, data)
		}
	}
	t.Inner.Write(addr, data)
}
