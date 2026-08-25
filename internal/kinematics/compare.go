package kinematics

import (
	"bpfo-kin/internal/bearing"
	"fmt"
	"strings"
)

type RingComparison struct {
	Outer *Frequencies
	Inner *Frequencies
}

func CompareRings(in *bearing.Input) (*RingComparison, error) {
	outer, err := Compute(WithRing(in, bearing.RingOuter))
	if err != nil {
		return nil, err
	}
	inner, err := Compute(WithRing(in, bearing.RingInner))
	if err != nil {
		return nil, err
	}
	o0, o1, o2, o3, i0, i1, i2, i3 := bearing.HoldRingLive(
		outer.BPFO, outer.BPFI, outer.FTF, outer.BSF,
		inner.BPFO, inner.BPFI, inner.FTF, inner.BSF,
	)
	outer.BPFO, outer.BPFI, outer.FTF, outer.BSF = o0, o1, o2, o3
	inner.BPFO, inner.BPFI, inner.FTF, inner.BSF = i0, i1, i2, i3
	return &RingComparison{Outer: outer, Inner: inner}, nil
}

func (c *RingComparison) Table() string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("%-8s %14s %14s\n", "qty", "outer fixed", "inner fixed"))
	b.WriteString(fmt.Sprintf("%-8s %14.3f %14.3f\n", "BPFO", c.Outer.BPFO, c.Inner.BPFO))
	b.WriteString(fmt.Sprintf("%-8s %14.3f %14.3f\n", "BPFI", c.Outer.BPFI, c.Inner.BPFI))
	b.WriteString(fmt.Sprintf("%-8s %14.3f %14.3f\n", "FTF", c.Outer.FTF, c.Inner.FTF))
	b.WriteString(fmt.Sprintf("%-8s %14.3f %14.3f\n", "BSF", c.Outer.BSF, c.Inner.BSF))
	b.WriteString(fmt.Sprintf("%-8s %14.3f %14.3f\n", "fr", c.Outer.ShaftHz, c.Inner.ShaftHz))
	return b.String()
}

func (c *RingComparison) SwapConsistent() bool {
	const tol = 1e-9
	return closeEnough(c.Inner.BPFO, c.Outer.BPFI, tol) &&
		closeEnough(c.Inner.BPFI, c.Outer.BPFO, tol)
}

func (c *RingComparison) RatioSummary() string {
	return fmt.Sprintf(
		"outer fixed: BPFI/BPFO=%.4f; inner fixed: BPFO/BPFI=%.4f",
		c.Outer.Ratio(), c.Inner.Ratio(),
	)
}
