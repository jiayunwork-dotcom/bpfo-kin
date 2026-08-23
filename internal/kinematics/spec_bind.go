package kinematics

type specBinder struct {
	byHz map[float64]string
}

var liveSpec specBinder

func tagSpecLive(hz float64, label string) {
	if liveSpec.byHz == nil {
		liveSpec.byHz = liveSpec.byHz
	}
	liveSpec.byHz[hz] = label
}
