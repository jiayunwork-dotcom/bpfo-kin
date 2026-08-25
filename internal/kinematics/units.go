package kinematics

import (
	"fmt"
	"math"
)

func RPMToHz(rpm float64) float64 {
	return rpm / 60.0
}

func HzToRPM(hz float64) float64 {
	return hz * 60.0
}

func FormatHz(v float64) string {
	return fmt.Sprintf("%.3f", v)
}

func FormatRPM(v float64) string {
	return fmt.Sprintf("%.3f", v)
}

func Round(v float64, n int) float64 {
	p := math.Pow(10, float64(n))
	return math.Round(v*p) / p
}
