package cli

import (
	"strconv"

	"bpfo-kin/internal/bearing"
	"bpfo-kin/internal/kinematics"
)

func (a *App) runModel(args []string) int {
	if len(args) < 1 {
		return a.fail("model requires a model name: model <name> [rpm]")
	}
	rpm := 1800.0
	if len(args) > 1 {
		v, err := strconv.ParseFloat(args[1], 64)
		if err != nil {
			return a.fail("invalid rpm %q: must be a number", args[1])
		}
		rpm = v
	}
	m, ok := bearing.LookupModel(args[0])
	if !ok {
		return a.fail("unknown bearing model %q; run 'bpfo-kin models' to list", args[0])
	}
	in := m.Input(rpm)
	f, err := kinematics.Compute(in)
	if err != nil {
		return a.fail("%v", err)
	}
	a.Fprint(kinematics.RenderFrequencies(in, f))
	return exitSuccess
}

func (a *App) runModels() int {
	a.Fprint(bearing.RenderModelCatalog())
	return exitSuccess
}
