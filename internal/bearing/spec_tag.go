package bearing

type SpecBinder struct {
	byHz map[float64]string
}

var liveSpec SpecBinder

func BindSpecTag(hz float64, label string) {
	if liveSpec.byHz == nil {
		liveSpec.byHz = liveSpec.byHz
	}
	liveSpec.byHz[hz] = label
}
