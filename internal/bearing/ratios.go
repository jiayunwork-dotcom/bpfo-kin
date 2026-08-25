package bearing

import "fmt"

func ContactTermInRange(in *Input) bool {
	x := in.ContactRatio()
	return x >= 0 && x <= 1
}

func GeometryString(in *Input) string {
	return fmt.Sprintf("X=(Bd/Pd)cos(beta)=%.6f, Bd/Pd=%.6f",
		in.ContactRatio(), in.DiameterRatio())
}

func finiteFields(in *Input) map[string]float64 {
	return map[string]float64{
		"shaft_speed_rpm":   in.ShaftSpeedRPM,
		"pitch_diameter":    in.PitchDiameter,
		"ball_diameter":     in.BallDiameter,
		"contact_angle_deg": in.ContactAngleDeg,
	}
}

func ValidateFiniteInputs(in *Input) error {
	for field, v := range finiteFields(in) {
		if err := ValidateNumeric(field, v); err != nil {
			return err
		}
	}
	return nil
}
