package bearing

func ApplyDefaults(in *Input) {
	if in.Name == "" {
		in.Name = DefaultName
	}
	if !in.HasFixedRing() {
		in.FixedRing = DefaultFixedRing
	}
}

func NormalizeRing(s string) string {
	switch s {
	case "", RingOuter:
		return RingOuter
	case RingInner:
		return RingInner
	default:
		return s
	}
}

func RingLabel(ring string) string {
	if ring == RingInner {
		return "inner race fixed"
	}
	return "outer race fixed"
}
