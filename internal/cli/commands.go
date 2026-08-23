package cli

import (
	"bpfo-kin/internal/bearing"
	"bpfo-kin/internal/kinematics"
)

// runFreqs 实现 freqs 子命令：加载算例并打印四个特征频率与转频边带。
//
// 这是工具的默认主命令。输入文件路径写 "-" 时从 stdin 读取。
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

// runValidate 实现 validate 子命令：只做物理校验并打印几何汇总。
//
// 合法输入打印一行 "valid: ..."；任何校验失败都以错误与退出码 1
// 结束。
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

// runCheck 实现 check 子命令：在输入算例上执行全部交叉规则核验。
//
// 核验内容包括转速加倍、滚动体数加倍、接触角余弦项与内外圈符号
// 互换。任一规则失败都以退出码 1 结束，便于脚本断言。
func (a *App) runCheck(path string) int {
	in, err := bearing.Load(path, a.Stdin)
	if err != nil {
		return a.fail("%v", err)
	}
	checks, err := kinematics.RunAllChecks(in)
	if err != nil {
		return a.fail("%v", err)
	}
	a.Fprint(kinematics.RenderChecks(in, checks))
	for _, c := range checks {
		if !c.Pass {
			return exitFailure
		}
	}
	return exitSuccess
}

// runRings 实现 rings 子命令：对照同一几何在外圈固定与内圈固定
// 下的四个特征频率。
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
