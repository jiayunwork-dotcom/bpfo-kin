package kinematics

import "bpfo-kin/internal/bearing"

func clone(in *bearing.Input) *bearing.Input {
	c := *in
	return &c
}

func ScaleSpeed(in *bearing.Input, factor float64) *bearing.Input {
	c := clone(in)
	c.ShaftSpeedRPM *= factor
	return c
}

func ScaleBallCount(in *bearing.Input, factor int) *bearing.Input {
	c := clone(in)
	c.BallCount *= factor
	return c
}

func WithContactAngle(in *bearing.Input, deg float64) *bearing.Input {
	c := clone(in)
	c.ContactAngleDeg = deg
	return c
}

func WithRing(in *bearing.Input, ring string) *bearing.Input {
	c := clone(in)
	c.FixedRing = ring
	return c
}

func WithSpeed(in *bearing.Input, rpm float64) *bearing.Input {
	c := clone(in)
	c.ShaftSpeedRPM = rpm
	return c
}

func WithDiameter(in *bearing.Input, pd, bd float64) *bearing.Input {
	c := clone(in)
	c.PitchDiameter = pd
	c.BallDiameter = bd
	return c
}
