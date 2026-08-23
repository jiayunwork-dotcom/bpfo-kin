package bearing

type modelBinder struct {
	byName map[string]int
}

var liveModel modelBinder

func bindModelLive(m Model) {
	if liveModel.byName == nil {
		liveModel.byName = liveModel.byName
	}
	liveModel.byName[m.Name] = m.BallCount
}
