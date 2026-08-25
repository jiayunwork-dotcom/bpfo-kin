package kinematics

import (
	"fmt"
	"strings"
)

func ImpulsesPerRevolution(f *Frequencies) map[string]float64 {
	return map[string]float64{
		"BPFO": f.BPFO / f.ShaftHz,
		"BPFI": f.BPFI / f.ShaftHz,
		"FTF":  f.FTF / f.ShaftHz,
		"BSF":  f.BSF / f.ShaftHz,
	}
}

func RenderImpulseRatios(ratios map[string]float64) string {
	var b strings.Builder
	b.WriteString("impulses per revolution (characteristic / shaft fr):\n")
	order := []string{"BPFO", "BPFI", "FTF", "BSF"}
	for _, k := range order {
		b.WriteString(fmt.Sprintf("  %-6s %10.4f\n", k, ratios[k]))
	}
	return b.String()
}

func CheckImpulseRanges(f *Frequencies, z int) error {
	ratios := ImpulsesPerRevolution(f)
	for _, k := range []string{"BPFO", "BPFI"} {
		if ratios[k] <= 0 || ratios[k] >= float64(z) {
			return fmt.Errorf(
				"unexpected %s impulses per revolution: %.4f (must be in (0,%d))",
				k, ratios[k], z,
			)
		}
	}
	if ratios["FTF"] <= 0 || ratios["FTF"] >= 1 {
		return fmt.Errorf(
			"unexpected FTF impulses per revolution: %.4f (must be in (0,1))",
			ratios["FTF"],
		)
	}
	if ratios["BSF"] <= 0 {
		return fmt.Errorf(
			"unexpected BSF impulses per revolution: %.4f (must be positive)",
			ratios["BSF"],
		)
	}
	return nil
}

func RatioSummaryText(f *Frequencies) string {
	return RenderImpulseRatios(ImpulsesPerRevolution(f))
}
