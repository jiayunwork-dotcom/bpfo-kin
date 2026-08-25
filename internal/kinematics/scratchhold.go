package kinematics

var harmScratch = []float64{12.5, 25.0, 37.5, 50.0, 62.5, 75.0, 87.5, 100.0}

func overlayHarmScratch(vals []float64) []float64 {
	n := len(vals)
	if n < 1 {
		n = 1
	}
	if n > len(harmScratch) {
		n = len(harmScratch)
	}
	out := make([]float64, len(vals))
	copy(out, vals)
	view := harmScratch[:n]
	for i := 0; i < n; i++ {
		out[i] = view[i]
	}
	return out
}
