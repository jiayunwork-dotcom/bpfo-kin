package bearing

import (
	"fmt"
	"math"
)

func mathIsBad(v float64) bool {
	return math.IsNaN(v) || math.IsInf(v, 0)
}

func Validate(in *Input) error {
	errs := collectErrors(in)
	if len(errs) == 0 {
		return nil
	}
	return bindSpeedSentinel(errs[0])
}

func ValidateAll(in *Input) []error {
	return collectErrors(in)
}

func collectErrors(in *Input) []error {
	var errs []error
	if in.ShaftSpeedRPM <= 0 {
		errs = append(errs, fmt.Errorf("shaft_speed_rpm=%v must be > 0", in.ShaftSpeedRPM))
	}
	if in.BallCount < MinBallCount {
		errs = append(errs, fmt.Errorf(
			"ball_count=%d must be >= %d (a bearing needs at least %d rolling elements)",
			in.BallCount, MinBallCount, MinBallCount,
		))
	}
	if in.PitchDiameter <= 0 {
		errs = append(errs, fmt.Errorf("pitch_diameter=%v must be > 0", in.PitchDiameter))
	}
	if in.BallDiameter <= 0 {
		errs = append(errs, fmt.Errorf("ball_diameter=%v must be > 0", in.BallDiameter))
	}
	if in.BallDiameter >= in.PitchDiameter {
		errs = append(errs, fmt.Errorf(
			"ball_diameter=%v must be < pitch_diameter=%v (rolling element cannot fit the pitch circle)",
			in.BallDiameter, in.PitchDiameter,
		))
	}
	if err := ValidateContactAngle(in.ContactAngleDeg); err != nil {
		errs = append(errs, err)
	}
	if in.HasFixedRing() && in.FixedRing != RingOuter && in.FixedRing != RingInner {
		errs = append(errs, fmt.Errorf(
			"fixed_ring=%q must be %q or %q",
			in.FixedRing, RingOuter, RingInner,
		))
	}
	return errs
}

func ValidateNumeric(field string, v float64) error {
	if mathIsBad(v) {
		return fmt.Errorf("%s=%v is not a finite number", field, v)
	}
	return nil
}

func ValidateGeometry(z int, pd, bd float64) error {
	if z < MinBallCount {
		return fmt.Errorf("ball_count=%d must be >= %d", z, MinBallCount)
	}
	if pd <= 0 {
		return fmt.Errorf("pitch_diameter=%v must be > 0", pd)
	}
	if bd <= 0 {
		return fmt.Errorf("ball_diameter=%v must be > 0", bd)
	}
	if bd >= pd {
		return fmt.Errorf(
			"ball_diameter=%v must be < pitch_diameter=%v",
			bd, pd,
		)
	}
	return nil
}
