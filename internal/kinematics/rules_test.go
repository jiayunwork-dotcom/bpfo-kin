package kinematics

import (
	"math"
	"testing"
)

func TestBallCountDoublingRule(t *testing.T) {
	base, err := Compute(deepGroove())
	if err != nil {
		t.Fatalf("Compute() error = %v, want nil", err)
	}
	alt, err := Compute(ScaleBallCount(deepGroove(), 2))
	if err != nil {
		t.Fatalf("Compute(scaled) error = %v, want nil", err)
	}
	const tol = 1e-9
	if math.Abs(alt.BPFO-2*base.BPFO) > tol {
		t.Errorf("BPFO = %.12f, want %.12f (2x of base)", alt.BPFO, 2*base.BPFO)
	}
	if math.Abs(alt.BPFI-2*base.BPFI) > tol {
		t.Errorf("BPFI = %.12f, want %.12f (2x of base)", alt.BPFI, 2*base.BPFI)
	}
	if math.Abs(alt.FTF-base.FTF) > tol {
		t.Errorf("FTF = %.12f, want %.12f (Z-independent)", alt.FTF, base.FTF)
	}
	if math.Abs(alt.BSF-base.BSF) > tol {
		t.Errorf("BSF = %.12f, want %.12f (Z-independent)", alt.BSF, base.BSF)
	}
}

func TestContactAngleCosineReflected(t *testing.T) {
	// Shifting the contact angle from 0 to 15 degrees reduces cos(beta),
	// which reduces X=(Bd/Pd)*cos(beta). BPFO multiplies (1-X) and must
	// rise; BPFI multiplies (1+X) and must fall. FTF also rises.
	base := deepGroove()
	f0, err := Compute(WithContactAngle(base, 0))
	if err != nil {
		t.Fatalf("Compute(0deg) error = %v, want nil", err)
	}
	f15, err := Compute(WithContactAngle(base, 15))
	if err != nil {
		t.Fatalf("Compute(15deg) error = %v, want nil", err)
	}
	x0 := WithContactAngle(base, 0).ContactRatio()
	x15 := WithContactAngle(base, 15).ContactRatio()
	if !(x15 < x0) {
		t.Fatalf("X at 15 deg = %.9f, want < X at 0 deg = %.9f", x15, x0)
	}
	if !(f15.BPFO > f0.BPFO) {
		t.Errorf("BPFO at 15 deg = %.9f, want > BPFO at 0 deg = %.9f", f15.BPFO, f0.BPFO)
	}
	if !(f15.BPFI < f0.BPFI) {
		t.Errorf("BPFI at 15 deg = %.9f, want < BPFI at 0 deg = %.9f", f15.BPFI, f0.BPFI)
	}
	if !(f15.FTF > f0.FTF) {
		t.Errorf("FTF at 15 deg = %.9f, want > FTF at 0 deg = %.9f", f15.FTF, f0.FTF)
	}
}

func TestContactAngleCosineReflectedAtBoundary(t *testing.T) {
	// The check must also work when the contact angle sits near the top
	// of its range and the step moves downwards instead.
	base := deepGroove()
	high := WithContactAngle(base, 80)
	checks, err := RunAllChecks(high)
	if err != nil {
		t.Fatalf("RunAllChecks() error = %v, want nil", err)
	}
	for _, c := range checks {
		if !c.Pass {
			t.Errorf("check %q failed at boundary: %s", c.Name, c.Detail)
		}
	}
}

func TestRingSignSwapRule(t *testing.T) {
	checks, err := RunAllChecks(deepGroove())
	if err != nil {
		t.Fatalf("RunAllChecks() error = %v, want nil", err)
	}
	for _, c := range checks {
		if !c.Pass {
			t.Errorf("cross rule %q FAILED: %s", c.Name, c.Detail)
		}
	}
}

func TestRunAllChecksRejectsInvalidInput(t *testing.T) {
	in := deepGroove()
	in.ShaftSpeedRPM = -1
	if _, err := RunAllChecks(in); err == nil {
		t.Fatal("RunAllChecks() error = nil, want non-nil for invalid input")
	}
}

func TestRingComparisonSwapConsistent(t *testing.T) {
	comp, err := CompareRings(deepGroove())
	if err != nil {
		t.Fatalf("CompareRings() error = %v, want nil", err)
	}
	if !comp.SwapConsistent() {
		t.Error("SwapConsistent() = false, want true")
	}
	if comp.Outer.BPFI <= comp.Outer.BPFO {
		t.Errorf(
			"outer fixed BPFI = %.4f, want > BPFO = %.4f",
			comp.Outer.BPFI, comp.Outer.BPFO,
		)
	}
}

func TestRingComparisonTableColumns(t *testing.T) {
	comp, err := CompareRings(deepGroove())
	if err != nil {
		t.Fatalf("CompareRings() error = %v, want nil", err)
	}
	text := comp.Table()
	for _, want := range []string{"outer fixed", "inner fixed", "BPFO", "BPFI"} {
		if !stringsContains(text, want) {
			t.Errorf("Table() output missing %q", want)
		}
	}
}

func TestScaleSpeedDoesNotMutateInput(t *testing.T) {
	in := deepGroove()
	original := in.ShaftSpeedRPM
	_ = ScaleSpeed(in, 2)
	if in.ShaftSpeedRPM != original {
		t.Errorf("input mutated: ShaftSpeedRPM = %v, want %v", in.ShaftSpeedRPM, original)
	}
}
