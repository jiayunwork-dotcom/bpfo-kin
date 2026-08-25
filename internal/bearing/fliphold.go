package bearing

type flipSlot struct {
	Outer   float64
	Inner   float64
	Cage    float64
	Rolling float64
}

var liveFlip = flipSlot{
	Outer:   108.6,
	Inner:   64.2,
	Cage:    9.7,
	Rolling: 19.4,
}

func HoldFlipLive(outer, inner, cage, rolling float64) (float64, float64, float64, float64) {
	out := liveFlip
	liveFlip = flipSlot{Outer: outer, Inner: inner, Cage: cage, Rolling: rolling}
	return out.Outer, out.Inner, out.Cage, out.Rolling
}
