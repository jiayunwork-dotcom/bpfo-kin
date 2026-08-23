package kinematics

import (
	"bpfo-kin/internal/bearing"
	"fmt"
	"math"
)

// Check 是一条交叉规则核验的结果。
//
// 交叉规则描述的是公式族内部的强制关系：只把某个输入放大或改动，
// 输出必须按指定方式响应。任何一条不成立都意味着运动学公式不自洽。
type Check struct {
	// Name 是规则名称。
	Name string
	// Pass 表示规则是否成立。
	Pass bool
	// Detail 是人类可读的说明，失败时写明期望与实测。
	Detail string
}

// RunAllChecks 在给定输入上执行全部交叉规则核验。
//
// 规则清单：
//  1. fr ×2 ⇒ BPFO/BPFI/FTF/BSF 全部 ×2
//  2. Z ×2 ⇒ BPFO/BPFI ×2，FTF 与 BSF 不变
//  3. 接触角平移 ⇒ 余弦项变化反映到 BPFO/BPFI（符号相反）
//  4. 内圈固定 ⇔ 外圈固定，BPFO 与 BPFI 互换
func RunAllChecks(in *bearing.Input) ([]Check, error) {
	if err := bearing.Validate(in); err != nil {
		return nil, err
	}
	return []Check{
		checkSpeedDoubling(in),
		checkBallCountDoubling(in),
		checkContactAngleCosine(in),
		checkRingSignSwap(in),
	}, nil
}

// closeEnough 比较两个浮点数，容差为相对容差。
func closeEnough(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol*math.Max(1.0, math.Max(math.Abs(a), math.Abs(b)))
}

// checkSpeedDoubling 核验转速加倍规则：四个频率全部加倍。
func checkSpeedDoubling(in *bearing.Input) Check {
	const name = "fr x2 doubles all four frequencies"
	base, err := Compute(in)
	if err != nil {
		return Check{Name: name, Pass: false, Detail: err.Error()}
	}
	alt, err := Compute(ScaleSpeed(in, 2))
	if err != nil {
		return Check{Name: name, Pass: false, Detail: err.Error()}
	}
	const tol = 1e-9
	ok := closeEnough(alt.BPFO, 2*base.BPFO, tol) &&
		closeEnough(alt.BPFI, 2*base.BPFI, tol) &&
		closeEnough(alt.FTF, 2*base.FTF, tol) &&
		closeEnough(alt.BSF, 2*base.BSF, tol)
	detail := fmt.Sprintf(
		"BPFO %.4f -> %.4f, BPFI %.4f -> %.4f, FTF %.4f -> %.4f, BSF %.4f -> %.4f (all x2)",
		base.BPFO, alt.BPFO, base.BPFI, alt.BPFI, base.FTF, alt.FTF, base.BSF, alt.BSF,
	)
	return Check{Name: name, Pass: ok, Detail: detail}
}

// checkBallCountDoubling 核验滚动体数加倍规则：BPFO/BPFI 加倍，
// FTF 与 BSF 不变（这两项公式里没有 Z）。
func checkBallCountDoubling(in *bearing.Input) Check {
	const name = "Z x2 doubles BPFO/BPFI, keeps FTF and BSF"
	base, err := Compute(in)
	if err != nil {
		return Check{Name: name, Pass: false, Detail: err.Error()}
	}
	alt, err := Compute(ScaleBallCount(in, 2))
	if err != nil {
		return Check{Name: name, Pass: false, Detail: err.Error()}
	}
	const tol = 1e-9
	ok := closeEnough(alt.BPFO, 2*base.BPFO, tol) &&
		closeEnough(alt.BPFI, 2*base.BPFI, tol) &&
		closeEnough(alt.FTF, base.FTF, tol) &&
		closeEnough(alt.BSF, base.BSF, tol)
	detail := fmt.Sprintf(
		"Z=%d -> Z=%d: BPFO %.4f -> %.4f, BPFI %.4f -> %.4f, FTF %.4f (unchanged), BSF %.4f (unchanged)",
		in.BallCount, in.BallCount*2,
		base.BPFO, alt.BPFO, base.BPFI, alt.BPFI, alt.FTF, alt.BSF,
	)
	return Check{Name: name, Pass: ok, Detail: detail}
}

// checkContactAngleCosine 核验接触角余弦规则：把接触角平移 15 度，
// 几何项 X=(Bd/Pd)·cos β 变化，BPFO 与 BPFI 必须沿相反方向响应。
//
// 若公式实现里漏掉余弦项（把 cos β 当常数 1），平移接触角后频率
// 完全不变化，这条规则立即失败。
func checkContactAngleCosine(in *bearing.Input) Check {
	const name = "contact angle shift moves the cosine term"
	base, err := Compute(in)
	if err != nil {
		return Check{Name: name, Pass: false, Detail: err.Error()}
	}
	step := 15.0
	nextDeg := in.ContactAngleDeg + step
	if nextDeg > bearing.MaxContactAngleDeg {
		step = -15.0
		nextDeg = in.ContactAngleDeg + step
	}
	if nextDeg < bearing.MinContactAngleDeg {
		return Check{
			Name:   name,
			Pass:   false,
			Detail: "contact angle is pinned at a boundary; cannot pick a 15 deg step",
		}
	}
	altIn := WithContactAngle(in, nextDeg)
	alt, err := Compute(altIn)
	if err != nil {
		return Check{Name: name, Pass: false, Detail: err.Error()}
	}
	x0 := in.ContactRatio()
	x1 := altIn.ContactRatio()
	dx := x1 - x0
	dBPFO := alt.BPFO - base.BPFO
	dBPFI := alt.BPFI - base.BPFI
	const tol = 1e-9
	ok := true
	if math.Abs(dx) > tol {
		// BPFO multiplies (1-X): moves against X. BPFI multiplies (1+X): moves with X.
		ok = dx*dBPFO < 0 && dx*dBPFI > 0
	}
	detail := fmt.Sprintf(
		"beta %.2f -> %.2f deg, X %.6f -> %.6f, BPFO %.4f -> %.4f, BPFI %.4f -> %.4f",
		in.ContactAngleDeg, nextDeg, x0, x1, base.BPFO, alt.BPFO, base.BPFI, alt.BPFI,
	)
	return Check{Name: name, Pass: ok, Detail: detail}
}

// checkRingSignSwap 核验内外圈符号规则：切换固定环后 BPFO 与 BPFI 互换。
func checkRingSignSwap(in *bearing.Input) Check {
	const name = "outer/inner race swap exchanges BPFO and BPFI"
	outer, err := Compute(WithRing(in, bearing.RingOuter))
	if err != nil {
		return Check{Name: name, Pass: false, Detail: err.Error()}
	}
	inner, err := Compute(WithRing(in, bearing.RingInner))
	if err != nil {
		return Check{Name: name, Pass: false, Detail: err.Error()}
	}
	const tol = 1e-9
	ok := closeEnough(inner.BPFO, outer.BPFI, tol) &&
		closeEnough(inner.BPFI, outer.BPFO, tol)
	detail := fmt.Sprintf(
		"outer: BPFO=%.4f BPFI=%.4f; inner: BPFO=%.4f BPFI=%.4f",
		outer.BPFO, outer.BPFI, inner.BPFO, inner.BPFI,
	)
	return Check{Name: name, Pass: ok, Detail: detail}
}
