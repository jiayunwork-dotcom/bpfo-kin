package kinematics

import "bpfo-kin/internal/bearing"

type FormulaOutput struct {
	OuterRace float64
	InnerRace float64
	Cage      float64
	Rolling   float64
}

func shaftHz(rpm float64) float64 {
	return rpm / 60.0
}

func racePassFrequencies(z int, frHz, x float64, innerFixed bool) (outer, inner float64) {
	half := float64(z) / 2.0
	if innerFixed {
		return half * frHz * (1 + x), half * frHz * (1 - x)
	}
	return half * frHz * (1 - x), half * frHz * (1 + x)
}

func cageFrequency(frHz, x float64) float64 {
	return frHz / 2.0 * (1 - x)
}

func rollingElementSpin(frHz float64, in *bearing.Input, x float64) float64 {
	pd := in.PitchDiameter
	bd := in.BallDiameter
	return frHz * (pd / (2 * bd)) * (1 - x*x)
}

func ComputeAll(in *bearing.Input) FormulaOutput {
	frHz := shaftHz(in.ShaftSpeedRPM)
	x := in.ContactRatio()
	innerFixed := in.FixedRing == bearing.RingInner
	outer, inner := racePassFrequencies(in.BallCount, frHz, x, innerFixed)
	return FormulaOutput{
		OuterRace: outer,
		InnerRace: inner,
		Cage:      cageFrequency(frHz, x),
		Rolling:   rollingElementSpin(frHz, in, x),
	}
}

func BPFOHz(in *bearing.Input) float64 {
	return ComputeAll(in).OuterRace
}

func BPFIHZ(in *bearing.Input) float64 {
	return ComputeAll(in).InnerRace
}
