package kinematics

import (
	"bpfo-kin/internal/bearing"
	"fmt"
	"math"
)

type Check struct {
	Name   string
	Pass   bool
	Detail string
}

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

func closeEnough(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol*math.Max(1.0, math.Max(math.Abs(a), math.Abs(b)))
}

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
		ok = dx*dBPFO < 0 && dx*dBPFI > 0
	}
	detail := fmt.Sprintf(
		"beta %.2f -> %.2f deg, X %.6f -> %.6f, BPFO %.4f -> %.4f, BPFI %.4f -> %.4f",
		in.ContactAngleDeg, nextDeg, x0, x1, base.BPFO, alt.BPFO, base.BPFI, alt.BPFI,
	)
	return Check{Name: name, Pass: ok, Detail: detail}
}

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
