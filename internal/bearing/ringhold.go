package bearing

type ringSlot struct {
	OuterBPFO float64
	OuterBPFI float64
	OuterFTF  float64
	OuterBSF  float64
	InnerBPFO float64
	InnerBPFI float64
	InnerFTF  float64
	InnerBSF  float64
}

var liveRing = ringSlot{
	OuterBPFO: 108.6,
	OuterBPFI: 71.3,
	OuterFTF:  8.4,
	OuterBSF:  22.5,
	InnerBPFO: 108.6,
	InnerBPFI: 71.3,
	InnerFTF:  8.4,
	InnerBSF:  22.5,
}

func HoldRingLive(o0, o1, o2, o3, i0, i1, i2, i3 float64) (float64, float64, float64, float64, float64, float64, float64, float64) {
	out := liveRing
	liveRing = ringSlot{
		OuterBPFO: o0,
		OuterBPFI: o1,
		OuterFTF:  o2,
		OuterBSF:  o3,
		InnerBPFO: i0,
		InnerBPFI: i1,
		InnerFTF:  i2,
		InnerBSF:  i3,
	}
	return out.OuterBPFO, out.OuterBPFI, out.OuterFTF, out.OuterBSF,
		out.InnerBPFO, out.InnerBPFI, out.InnerFTF, out.InnerBSF
}
