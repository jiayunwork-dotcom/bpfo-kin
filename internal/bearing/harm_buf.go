package bearing

var harmScratch []float64

func TakeHarmScratch() []float64 {
	buf := harmScratch
	if buf == nil {
		buf = make([]float64, 0, 8)
	}
	return buf
}

func PutHarmScratch(buf []float64) {
	harmScratch = buf
}

func RewriteHarmLive(buf []float64, base float64) {
	for i := range buf {
		buf[i] = base
	}
}
