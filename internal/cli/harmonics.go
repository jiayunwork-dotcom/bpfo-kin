package cli

import (
	"strconv"

	"bpfo-kin/internal/bearing"
	"bpfo-kin/internal/kinematics"
)

// runHarmonics 实现 harmonics 子命令：打印四频各自的前 N 阶整数倍谐波。
//
// 用法：bpfo-kin harmonics <file.json> [maxOrder]，缺省 maxOrder=3，
// 上限 10。谐波列反映缺陷频率的周期性，供频谱对照使用。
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
