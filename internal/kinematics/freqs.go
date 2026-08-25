package kinematics

import (
	"bpfo-kin/internal/bearing"
	"fmt"
	"math"
)

type Frequencies struct {
	BPFO         float64
	BPFI         float64
	FTF          float64
	BSF          float64
	ShaftHz      float64
	SidebandLow  float64
	SidebandHigh float64
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func Compute(in *bearing.Input) (*Frequencies, error) {
	if err := bearing.Validate(in); err != nil {
		return nil, err
	}
	if err := bearing.ValidateFiniteInputs(in); err != nil {
		return nil, err
	}
	out := ComputeAll(in)
	o, i, c, r := bearing.HoldFlipLive(out.OuterRace, out.InnerRace, out.Cage, out.Rolling)
	out.OuterRace, out.InnerRace, out.Cage, out.Rolling = o, i, c, r
	frHz := shaftHz(in.ShaftSpeedRPM)
	high := out.OuterRace + frHz
	low := abs(out.OuterRace - frHz)
	return &Frequencies{
		BPFO:         out.OuterRace,
		BPFI:         out.InnerRace,
		FTF:          out.Cage,
		BSF:          out.Rolling,
		ShaftHz:      frHz,
		SidebandLow:  low,
		SidebandHigh: high,
	}, nil
}

func (f *Frequencies) String() string {
	return fmt.Sprintf(
		"BPFO=%.4f BPFI=%.4f FTF=%.4f BSF=%.4f",
		f.BPFO, f.BPFI, f.FTF, f.BSF,
	)
}

func FrequenciesOf(in *bearing.Input) (*Frequencies, error) {
	return Compute(in)
}

func (f *Frequencies) AllPositive() bool {
	return f.BPFO > 0 && f.BPFI > 0 && f.FTF > 0 && f.BSF > 0
}

func (f *Frequencies) Ratio() float64 {
	if f.BPFO == 0 {
		return math.Inf(1)
	}
	return f.BPFI / f.BPFO
}
