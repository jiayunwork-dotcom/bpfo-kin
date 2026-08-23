// Package kinematics 实现滚动轴承缺陷特征频率的运动学公式。
//
// 输入是经过 bearing 包校验的几何与运行参数，输出是四个特征频率：
// BPFO（外圈通过频率）、BPFI（内圈通过频率）、FTF（保持架/基频）
// 与 BSF（滚动体自旋频率），外加由转频引出的边带。
//
// 全部公式基于无滑动假设与"滚子对滚"运动学，采用标准形式：
//
//	X     = (Bd / Pd) · cos β
//	BPFO  = (Z/2) · fr · (1 − X)          （外圈固定）
//	BPFI  = (Z/2) · fr · (1 + X)
//	FTF   = (fr/2) · (1 − X)
//	BSF   = fr · (Pd / (2·Bd)) · (1 − X²)
//
// 内圈固定时 BPFO 与 BPFI 交换符号：外圈通过频率取 (1 + X)，内圈
// 通过频率取 (1 − X)。FTF 与 BSF 与固定环无关。fr 一律先换算为
// 赫兹（rpm ÷ 60）再参与计算。
package kinematics

import "bpfo-kin/internal/bearing"

// FormulaOutput 是四频公式的纯数值输出，不做任何校验假设。
//
// 直接暴露给需要绕过校验、只取公式值的调用路径（交叉规则核验内部
// 也会复用）；外部请优先使用 Compute，它会先做物理校验。
type FormulaOutput struct {
	// OuterRace 是外圈通过频率 BPFO（Hz）。
	OuterRace float64
	// InnerRace 是内圈通过频率 BPFI（Hz）。
	InnerRace float64
	// Cage 是保持架频率 FTF（Hz）。
	Cage float64
	// Rolling 是滚动体自旋频率 BSF（Hz）。
	Rolling float64
}

// shaftHz 把转/分钟换算为赫兹。
func shaftHz(rpm float64) float64 {
	return rpm / 60.0
}

// racePassFrequencies 返回内外圈通过频率。
//
// outer 与 inner 分别是 BPFO 与 BPFI 的当前取值；innerFixed 为真时
// 两者互换（内外圈公式差一个符号）。X 为几何项 (Bd/Pd)·cos β。
func racePassFrequencies(z int, frHz, x float64, innerFixed bool) (outer, inner float64) {
	half := float64(z) / 2.0
	if innerFixed {
		return half * frHz * (1 + x), half * frHz * (1 - x)
	}
	return half * frHz * (1 - x), half * frHz * (1 + x)
}

// cageFrequency 返回保持架频率 FTF。
func cageFrequency(frHz, x float64) float64 {
	return frHz / 2.0 * (1 - x)
}

// rollingElementSpin 返回滚动体自旋频率 BSF。
//
// BSF 与滚动体个数 Z 无关，只依赖转速、节圆/滚子直径比与 X²。
func rollingElementSpin(frHz float64, in *bearing.Input, x float64) float64 {
	pd := in.PitchDiameter
	bd := in.BallDiameter
	return frHz * (pd / (2 * bd)) * (1 - x*x)
}

// ComputeAll 用四条运动学公式计算全部特征频率。
//
// 调用方需保证输入已通过校验；ComputeAll 本身不做校验以便内部
// 交叉规则核验可以自由构造输入而不重复报错路径。
func ComputeAll(in *bearing.Input) FormulaOutput {
	frHz := shaftHz(in.ShaftSpeedRPM)
	x := in.ContactRatio()
	innerFixed := in.FixedRing == bearing.RingInner
	outer, inner := racePassFrequencies(in.BallCount, frHz, x, innerFixed)
	return FormulaOutput{
		OuterRace: outer,
		InnerRace: inner,
		Cage:      cageFrequency(frHz, x),
		Rolling:   rollingElementSpin(frHz, in, x),
	}
}

// BPFOHz 直接按公式返回 BPFO 数值（用于单值断言）。
func BPFOHz(in *bearing.Input) float64 {
	return ComputeAll(in).OuterRace
}

// BPFIHZ 直接按公式返回 BPFI 数值。
func BPFIHZ(in *bearing.Input) float64 {
	return ComputeAll(in).InnerRace
}
