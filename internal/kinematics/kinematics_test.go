package kinematics

import (
	"math"
	"strings"
	"testing"

	"bpfo-kin/internal/bearing"
)

// stringsContains is a small alias so tests read cleanly.
func stringsContains(s, sub string) bool {
	return strings.Contains(s, sub)
}

// deepGroove returns a consistent 6205-style deep groove ball bearing.
func deepGroove() *bearing.Input {
	return &bearing.Input{
		Name:            "test 6205",
		ShaftSpeedRPM:   1800,
		BallCount:       9,
		PitchDiameter:   39.0,
		BallDiameter:    7.94,
		ContactAngleDeg: 0,
		FixedRing:       bearing.RingOuter,
	}
}

func TestZeroBetaBaseline(t *testing.T) {
	f, err := Compute(deepGroove())
	if err != nil {
		t.Fatalf("Compute() error = %v, want nil", err)
	}
	fr := 1800.0 / 60.0
	x := 7.94 / 39.0
	wantBPFO := (9.0 / 2.0) * fr * (1 - x)
	wantBPFI := (9.0 / 2.0) * fr * (1 + x)
	wantFTF := fr / 2.0 * (1 - x)
	wantBSF := fr * (39.0 / (2 * 7.94)) * (1 - x*x)
	const tol = 1e-9
	if math.Abs(f.BPFO-wantBPFO) > tol {
		t.Errorf("BPFO = %.12f, want %.12f", f.BPFO, wantBPFO)
	}
	if math.Abs(f.BPFI-wantBPFI) > tol {
		t.Errorf("BPFI = %.12f, want %.12f", f.BPFI, wantBPFI)
	}
	if math.Abs(f.FTF-wantFTF) > tol {
		t.Errorf("FTF = %.12f, want %.12f", f.FTF, wantFTF)
	}
	if math.Abs(f.BSF-wantBSF) > tol {
		t.Errorf("BSF = %.12f, want %.12f", f.BSF, wantBSF)
	}
}

func TestBPFIGreaterThanBPFO(t *testing.T) {
	f, err := Compute(deepGroove())
	if err != nil {
		t.Fatalf("Compute() error = %v, want nil", err)
	}
	if f.BPFI <= f.BPFO {
		t.Errorf("BPFI = %.4f Hz, want > BPFO = %.4f Hz for outer race fixed", f.BPFI, f.BPFO)
	}
	if err := Verify(deepGroove(), f); err != nil {
		t.Errorf("Verify() error = %v, want nil", err)
	}
}

func TestSpeedDoublingScalesAllFrequencies(t *testing.T) {
	base, err := Compute(deepGroove())
	if err != nil {
		t.Fatalf("Compute() error = %v, want nil", err)
	}
	doubled, err := Compute(ScaleSpeed(deepGroove(), 2))
	if err != nil {
		t.Fatalf("Compute(doubled) error = %v, want nil", err)
	}
	const tol = 1e-9
	cases := []struct {
		name string
		got  float64
		want float64
	}{
		{"BPFO", doubled.BPFO, 2 * base.BPFO},
		{"BPFI", doubled.BPFI, 2 * base.BPFI},
		{"FTF", doubled.FTF, 2 * base.FTF},
		{"BSF", doubled.BSF, 2 * base.BSF},
	}
	for _, c := range cases {
		if math.Abs(c.got-c.want) > tol {
			t.Errorf("%s = %.12f, want %.12f (2x of base)", c.name, c.got, c.want)
		}
	}
}

func TestInnerRingFlipsSigns(t *testing.T) {
	outer, err := Compute(WithRing(deepGroove(), bearing.RingOuter))
	if err != nil {
		t.Fatalf("Compute(outer) error = %v, want nil", err)
	}
	inner, err := Compute(WithRing(deepGroove(), bearing.RingInner))
	if err != nil {
		t.Fatalf("Compute(inner) error = %v, want nil", err)
	}
	const tol = 1e-9
	if math.Abs(inner.BPFO-outer.BPFI) > tol {
		t.Errorf("inner BPFO = %.12f, want outer BPFI = %.12f", inner.BPFO, outer.BPFI)
	}
	if math.Abs(inner.BPFI-outer.BPFO) > tol {
		t.Errorf("inner BPFI = %.12f, want outer BPFO = %.12f", inner.BPFI, outer.BPFO)
	}
	if math.Abs(inner.FTF-outer.FTF) > tol {
		t.Errorf("inner FTF = %.12f, want outer FTF = %.12f", inner.FTF, outer.FTF)
	}
	if math.Abs(inner.BSF-outer.BSF) > tol {
		t.Errorf("inner BSF = %.12f, want outer BSF = %.12f", inner.BSF, outer.BSF)
	}
}

func TestFTFAndBSFIndependentOfBallCount(t *testing.T) {
	a, err := Compute(deepGroove())
	if err != nil {
		t.Fatalf("Compute() error = %v, want nil", err)
	}
	b, err := Compute(ScaleBallCount(deepGroove(), 3))
	if err != nil {
		t.Fatalf("Compute(scaled) error = %v, want nil", err)
	}
	const tol = 1e-9
	if math.Abs(b.FTF-a.FTF) > tol {
		t.Errorf("FTF with Z*3 = %.12f, want %.12f (Z-independent)", b.FTF, a.FTF)
	}
	if math.Abs(b.BSF-a.BSF) > tol {
		t.Errorf("BSF with Z*3 = %.12f, want %.12f (Z-independent)", b.BSF, a.BSF)
	}
	if b.BPFO <= a.BPFO {
		t.Errorf("BPFO with Z*3 = %.12f, want > %.12f", b.BPFO, a.BPFO)
	}
}

func TestSidebandFrequencies(t *testing.T) {
	f, err := Compute(deepGroove())
	if err != nil {
		t.Fatalf("Compute() error = %v, want nil", err)
	}
	wantHigh := f.BPFO + f.ShaftHz
	wantLow := math.Abs(f.BPFO - f.ShaftHz)
	if math.Abs(f.SidebandHigh-wantHigh) > 1e-9 {
		t.Errorf("SidebandHigh = %.12f, want %.12f", f.SidebandHigh, wantHigh)
	}
	if math.Abs(f.SidebandLow-wantLow) > 1e-9 {
		t.Errorf("SidebandLow = %.12f, want %.12f", f.SidebandLow, wantLow)
	}
	if f.SidebandLow <= 0 || f.SidebandHigh <= 0 {
		t.Errorf("sidebands must be positive, got %.4f and %.4f", f.SidebandLow, f.SidebandHigh)
	}
}

func TestComputeRejectsZeroSpeed(t *testing.T) {
	in := deepGroove()
	in.ShaftSpeedRPM = 0
	if _, err := Compute(in); err == nil {
		t.Fatal("Compute() error = nil, want non-nil for zero speed")
	}
}

func TestAllPositiveFrequencies(t *testing.T) {
	f, err := Compute(deepGroove())
	if err != nil {
		t.Fatalf("Compute() error = %v, want nil", err)
	}
	if !f.AllPositive() {
		t.Errorf("AllPositive() = false, got %s", f)
	}
}

func TestRenderingContainsFourFrequencies(t *testing.T) {
	in := deepGroove()
	f, err := Compute(in)
	if err != nil {
		t.Fatalf("Compute() error = %v, want nil", err)
	}
	text := RenderFrequencies(in, f)
	for _, want := range []string{"BPFO", "BPFI", "FTF", "BSF", "sidebands"} {
		if !stringsContains(text, want) {
			t.Errorf("RenderFrequencies() output missing %q", want)
		}
	}
}
