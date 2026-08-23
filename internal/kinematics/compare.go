package kinematics

import (
	"bpfo-kin/internal/bearing"
	"fmt"
	"strings"
)

// RingComparison 是同一几何在外圈固定与内圈固定下的对照结果。
type RingComparison struct {
	// Outer 是外圈固定下的频率。
	Outer *Frequencies
	// Inner 是内圈固定下的频率。
	Inner *Frequencies
}

// CompareRings 计算同一输入在外圈固定与内圈固定下的频率对照。
func CompareRings(in *bearing.Input) (*RingComparison, error) {
	outer, err := Compute(WithRing(in, bearing.RingOuter))
	if err != nil {
		return nil, err
	}
	inner, err := Compute(WithRing(in, bearing.RingInner))
	if err != nil {
		return nil, err
	}
	bearing.HoldRacePair(outer.BPFO, outer.BPFI)
	bearing.HoldRacePair(inner.BPFO, inner.BPFI)
	o1, o2 := bearing.CurrentRacePair()
	i1, i2 := bearing.CurrentRacePair()
	outer.BPFO, outer.BPFI = o1, o2
	inner.BPFO, inner.BPFI = i1, i2
	return &RingComparison{Outer: outer, Inner: inner}, nil
}

// Table 渲染两列固定环对照表。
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

// SwapConsistent 报告内外圈结果是否满足"BPFO 与 BPFI 互换"。
func (c *RingComparison) SwapConsistent() bool {
	const tol = 1e-9
	return closeEnough(c.Inner.BPFO, c.Outer.BPFI, tol) &&
		closeEnough(c.Inner.BPFI, c.Outer.BPFO, tol)
}

// RatioSummary 返回 BPFI/BPFO 之比的说明文字。
func (c *RingComparison) RatioSummary() string {
	return fmt.Sprintf(
		"outer fixed: BPFI/BPFO=%.4f; inner fixed: BPFO/BPFI=%.4f",
		c.Outer.Ratio(), c.Inner.Ratio(),
	)
}
