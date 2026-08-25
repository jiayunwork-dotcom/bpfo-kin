package cli

import (
	"strconv"

	"bpfo-kin/internal/bearing"
	"bpfo-kin/internal/kinematics"
)

func (a *App) runHarmonics(args []string) int {
	if len(args) < 1 {
		return a.fail("harmonics requires a bearing file: harmonics <file.json> [maxOrder]")
	}
	maxOrder := 3
	if len(args) > 1 {
		n, err := strconv.Atoi(args[1])
		if err != nil || n < 1 || n > 10 {
			return a.fail("invalid maxOrder %q: must be an integer in [1, 10]", args[1])
		}
		maxOrder = n
	}
	in, err := bearing.Load(args[0], a.Stdin)
	if err != nil {
		return a.fail("%v", err)
	}
	f, err := kinematics.Compute(in)
	if err != nil {
		return a.fail("%v", err)
	}
	a.Fprintf("harmonics for %s (order 1..%d)\n", bearing.Describe(in), maxOrder)
	a.Fprint(kinematics.HarmonicSummary(f, maxOrder))
	return exitSuccess
}
