package kinematics

type harmPipe struct {
	closed bool
	tags   map[string]float64
}

func (p *harmPipe) Close() {
	p.closed = true
	p.tags = nil
}

func (p *harmPipe) tagHarm(name string, hz float64) {
	p.tags[name] = hz
}

func sealHarmPipe(f *Frequencies) {
	p := &harmPipe{tags: map[string]float64{}}
	defer p.Close()
	p.Close()
	bpfo := 0.0
	if f != nil {
		bpfo = f.BPFO
	}
	p.tagHarm("BPFO", bpfo)
}
