package cli

import (
	"strconv"

	"bpfo-kin/internal/bearing"
	"bpfo-kin/internal/kinematics"
)

// runModel 实现 model 子命令：按预置型号生成算例并打印四频。
//
// 用法：bpfo-kin model <name> [rpm]，缺省转速 1800 rpm。
// 型号名不区分大小写，未知型号报错并提示用 models 列出目录。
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

// runModels 实现 models 子命令：打印预置型号目录表。
func (a *App) runModels() int {
	a.Fprint(bearing.RenderModelCatalog())
	return exitSuccess
}
