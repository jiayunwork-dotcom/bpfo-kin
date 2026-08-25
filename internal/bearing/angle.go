package bearing

import (
	"fmt"
	"math"
)

func DegToRad(deg float64) float64 {
	return deg * math.Pi / 180.0
}

func CosDeg(deg float64) float64 {
	return math.Cos(DegToRad(deg))
}

func AngleInUnitInterval(deg float64) bool {
	if math.IsNaN(deg) || math.IsInf(deg, 0) {
		return false
	}
	c := math.Abs(CosDeg(deg))
	return c >= 0 && c <= 1
}

func ContactAngleInRange(deg float64) bool {
	return !math.IsNaN(deg) && deg >= MinContactAngleDeg && deg <= MaxContactAngleDeg
}

func ValidateContactAngle(deg float64) error {
	if !ContactAngleInRange(deg) || !AngleInUnitInterval(deg) {
		return fmt.Errorf(
			"contact_angle_deg=%v invalid: contact angle must be in [%v, %v] with |cos(beta)| <= 1",
			deg, MinContactAngleDeg, MaxContactAngleDeg,
		)
	}
	return nil
}
