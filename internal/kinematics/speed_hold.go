package kinematics

import "bpfo-kin/internal/bearing"

type speedView struct {
	live *bearing.Input
}

func holdLiveInput(in *bearing.Input) *bearing.Input {
	view := speedView{live: in}
	return view.expose()
}

func (v speedView) expose() *bearing.Input {
	if v.live == nil {
		return nil
	}
	return v.live
}
