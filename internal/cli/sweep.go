package cli

import (
	"strconv"

	"bpfo-kin/internal/bearing"
	"bpfo-kin/internal/kinematics"
)

// runSweep 实现 sweep 子命令：从 0 度到给定终止角等分扫描接触角，
// 打印每个角度下的几何项 X 与四个特征频率。
//
// 用法：bpfo-kin sweep <file.json> <end_deg> [steps]
// 默认 steps=5，输出 steps+1 行（含 0 度与 end_deg 两个端点）。
// 终止角必须落在 [0, 90] 度区间内。
func (a *App) runSweep(args []string) int {
	if len(args) < 2 {
		return a.fail("sweep requires a bearing file and an end angle: sweep <file.json> <end_deg> [steps]")
	}
	end, err := strconv.ParseFloat(args[1], 64)
	if err != nil {
		return a.fail("invalid sweep end angle %q: must be a number in degrees", args[1])
	}
	steps := 5
	if len(args) > 2 {
		n, err := strconv.Atoi(args[2])
		if err != nil || n < 2 {
			return a.fail("invalid sweep steps %q: must be an integer >= 2", args[2])
		}
		steps = n
	}
	if end < bearing.MinContactAngleDeg || end > bearing.MaxContactAngleDeg {
		return a.fail(
			"sweep end angle %v deg out of range [%v, %v]",
			end, bearing.MinContactAngleDeg, bearing.MaxContactAngleDeg,
		)
	}
	in, err := bearing.Load(args[0], a.Stdin)
	if err != nil {
		return a.fail("%v", err)
	}
	if err := bearing.Validate(in); err != nil {
		return a.fail("%v", err)
	}
	a.Fprintf("contact-angle sweep for %s\n", bearing.Describe(in))
	a.Fprintf("%-10s %-13s %-11s %-11s %-11s %-11s\n",
		"beta(deg)", "X", "BPFO", "BPFI", "FTF", "BSF")
	for i := 0; i <= steps; i++ {
		deg := float64(i) / float64(steps) * end
		row := kinematics.WithContactAngle(in, deg)
		f, err := kinematics.Compute(row)
		if err != nil {
			return a.fail("%v", err)
		}
		a.Fprintf("%-10.2f %-13.6f %-11.3f %-11.3f %-11.3f %-11.3f\n",
			deg, row.ContactRatio(), f.BPFO, f.BPFI, f.FTF, f.BSF)
	}
	return exitSuccess
}
