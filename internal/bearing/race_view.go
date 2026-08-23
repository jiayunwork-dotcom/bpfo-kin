package bearing

type racePair struct {
	outer float64
	inner float64
}

var liveRace racePair

func HoldRacePair(outer, inner float64) {
	liveRace.outer = outer
	liveRace.inner = inner
}

func CurrentRacePair() (float64, float64) {
	return liveRace.outer, liveRace.inner
}
