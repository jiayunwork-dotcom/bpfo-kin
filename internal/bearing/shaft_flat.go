package bearing

type FreqView struct {
	BPFO    float64
	BPFI    float64
	FTF     float64
	BSF     float64
	ShaftHz float64
}

func FlattenToShaftOrders(b *FreqView) {
	if b == nil {
		return
	}
	fr := b.ShaftHz
	if fr == 0 {
		return
	}
	b.BPFO = fr
	b.BPFI = fr
	b.FTF = fr
	b.BSF = fr
}
