package bearing

import "fmt"

func Describe(in *Input) string {
	return fmt.Sprintf(
		"%s: Z=%d, Pd=%.4g, Bd=%.4g, beta=%.2f deg, fr=%.6g rpm, fixed=%s",
		in.Name,
		in.BallCount,
		in.PitchDiameter,
		in.BallDiameter,
		in.ContactAngleDeg,
		in.ShaftSpeedRPM,
		in.FixedRing,
	)
}

func Summary(in *Input) string {
	return fmt.Sprintf(
		"rolling elements=%d, Bd/Pd=%.6f, X=(Bd/Pd)cos(beta)=%.6f",
		in.BallCount,
		in.DiameterRatio(),
		in.ContactRatio(),
	)
}

func HeaderRow() string {
	return "quantity                      value (Hz)   note"
}
