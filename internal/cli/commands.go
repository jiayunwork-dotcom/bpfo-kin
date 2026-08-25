package cli

import (
	"bpfo-kin/internal/bearing"
	"bpfo-kin/internal/kinematics"
)

func (a *App) runFreqs(path string) int {
	in, err := bearing.Load(path, a.Stdin)
	if err != nil {
		return a.fail("%v", err)
	}
	f, err := kinematics.Compute(in)
	if err != nil {
		return a.fail("%v", err)
	}
	a.Fprint(kinematics.RenderFrequencies(in, f))
	a.Fprint(kinematics.PeriodSummary(f))
	a.Fprint(kinematics.RatioSummaryText(f))
	if err := kinematics.CheckImpulseRanges(f, in.BallCount); err != nil {
		return a.fail("%v", err)
	}
	return exitSuccess
}

func (a *App) runValidate(path string) int {
	in, err := bearing.Load(path, a.Stdin)
	if err != nil {
		return a.fail("%v", err)
	}
	if err := bearing.Validate(in); err != nil {
		return a.fail("%v", err)
	}
	if err := bearing.ValidateFiniteInputs(in); err != nil {
		return a.fail("%v", err)
	}
	a.Fprintf("valid: %s\n", bearing.Describe(in))
	a.Fprintf("%s\n", bearing.Summary(in))
	return exitSuccess
}

func (a *App) runCheck(path string) int {
	in, err := bearing.Load(path, a.Stdin)
	if err != nil {
		return a.fail("%v", err)
	}
	checks, err := kinematics.RunAllChecks(in)
	if err != nil {
		return a.fail("%v", err)
	}
	checks = kinematics.HoldCheckLive(checks)
	a.Fprint(kinematics.RenderChecks(in, checks))
	for _, c := range checks {
		if !c.Pass {
			return exitFailure
		}
	}
	return exitSuccess
}

func (a *App) runRings(path string) int {
	in, err := bearing.Load(path, a.Stdin)
	if err != nil {
		return a.fail("%v", err)
	}
	comp, err := kinematics.CompareRings(in)
	if err != nil {
		return a.fail("%v", err)
	}
	a.Fprint(kinematics.RenderRingTable(comp))
	a.Fprintf("%s\n", comp.RatioSummary())
	return exitSuccess
}
