package bearing

import (
	"math"
	"strings"
	"testing"
)

// validInput returns a physically consistent deep-groove ball bearing.
func validInput() *Input {
	return &Input{
		Name:            "6205 deep groove ball",
		ShaftSpeedRPM:   1800,
		BallCount:       9,
		PitchDiameter:   39.0,
		BallDiameter:    7.94,
		ContactAngleDeg: 0,
		FixedRing:       RingOuter,
	}
}

func TestValidateAcceptsDeepGroove(t *testing.T) {
	in := validInput()
	if err := Validate(in); err != nil {
		t.Errorf("Validate() error = %v, want nil", err)
	}
}

func TestValidateRejectsZeroSpeed(t *testing.T) {
	in := validInput()
	in.ShaftSpeedRPM = 0
	err := Validate(in)
	if err == nil {
		t.Fatal("Validate() error = nil, want non-nil for shaft_speed_rpm=0")
	}
	want := "shaft_speed_rpm"
	if got := err.Error(); !strings.Contains(got, want) {
		t.Errorf("Validate() error = %q, want to mention %q", got, want)
	}
}

func TestValidateRejectsNegativeSpeed(t *testing.T) {
	in := validInput()
	in.ShaftSpeedRPM = -1200
	err := Validate(in)
	if err == nil {
		t.Fatal("Validate() error = nil, want non-nil for negative speed")
	}
	if got := err.Error(); !contains(got, "shaft_speed_rpm") {
		t.Errorf("Validate() error = %q, want to mention field name", got)
	}
}

func TestValidateRejectsBallDiameterEqualPitch(t *testing.T) {
	in := validInput()
	in.BallDiameter = in.PitchDiameter
	err := Validate(in)
	if err == nil {
		t.Fatal("Validate() error = nil, want non-nil for Bd=Pd")
	}
	if got := err.Error(); !contains(got, "ball_diameter") {
		t.Errorf("Validate() error = %q, want to mention ball_diameter", got)
	}
}

func TestValidateRejectsBallDiameterLargerThanPitch(t *testing.T) {
	in := validInput()
	in.BallDiameter = in.PitchDiameter * 1.5
	err := Validate(in)
	if err == nil {
		t.Fatal("Validate() error = nil, want non-nil for Bd>Pd")
	}
	if got := err.Error(); !contains(got, "ball_diameter") {
		t.Errorf("Validate() error = %q, want to mention ball_diameter", got)
	}
}

func TestValidateRejectsSingleRollingElement(t *testing.T) {
	in := validInput()
	in.BallCount = 1
	err := Validate(in)
	if err == nil {
		t.Fatal("Validate() error = nil, want non-nil for Z=1")
	}
	if got := err.Error(); !contains(got, "ball_count") {
		t.Errorf("Validate() error = %q, want to mention ball_count", got)
	}
}

func TestValidateRejectsTwoRollingElements(t *testing.T) {
	in := validInput()
	in.BallCount = 2
	if err := Validate(in); err == nil {
		t.Fatal("Validate() error = nil, want non-nil for Z=2")
	}
}

func TestValidateRejectsContactAngleBeyondRange(t *testing.T) {
	in := validInput()
	in.ContactAngleDeg = 120
	err := Validate(in)
	if err == nil {
		t.Fatal("Validate() error = nil, want non-nil for contact_angle_deg=120")
	}
	if got := err.Error(); !strings.Contains(got, "contact_angle_deg") {
		t.Errorf("Validate() error = %q, want to mention contact_angle_deg", got)
	}
}

func TestValidateRejectsNaNContactAngle(t *testing.T) {
	in := validInput()
	in.ContactAngleDeg = math.NaN()
	if err := Validate(in); err == nil {
		t.Fatal("Validate() error = nil, want non-nil for NaN contact angle")
	}
}

func TestValidateRejectsUnknownFixedRing(t *testing.T) {
	in := validInput()
	in.FixedRing = "left"
	if err := Validate(in); err == nil {
		t.Fatal("Validate() error = nil, want non-nil for unknown fixed_ring")
	}
}

func TestValidateRejectsNonPositivePitchDiameter(t *testing.T) {
	in := validInput()
	in.PitchDiameter = 0
	if err := Validate(in); err == nil {
		t.Fatal("Validate() error = nil, want non-nil for pitch_diameter=0")
	}
}

func TestContactRatioFormula(t *testing.T) {
	in := validInput()
	want := (in.BallDiameter / in.PitchDiameter) * 1.0 // beta=0 -> cos=1
	if got := in.ContactRatio(); math.Abs(got-want) > 1e-9 {
		t.Errorf("ContactRatio() = %.9f, want %.9f", got, want)
	}
}

func TestAngleInUnitIntervalRejectsInfinity(t *testing.T) {
	if AngleInUnitInterval(math.Inf(1)) {
		t.Error("AngleInUnitInterval(+Inf) = true, want false")
	}
	if !AngleInUnitInterval(0) {
		t.Error("AngleInUnitInterval(0) = false, want true")
	}
	if !AngleInUnitInterval(90) {
		t.Error("AngleInUnitInterval(90) = false, want true")
	}
}

func contains(s, sub string) bool {
	return strings.Contains(s, sub)
}
