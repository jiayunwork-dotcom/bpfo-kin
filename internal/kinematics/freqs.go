package kinematics

import (
	"bpfo-kin/internal/bearing"
	"fmt"
	"math"
)

// Frequencies 是四频计算的结果与派生量。
//
// 所有频率单位都是赫兹。BPFO/BPFI/FTF/BSF 是主输出；ShaftHz 是
// 转频换算后的对照值；SidebandLow 与 SidebandHigh 是转频边带
// （见侧带说明），其中低频一侧取绝对值，保证两者都是正数。
type Frequencies struct {
	// BPFO 是外圈通过频率（Hz）。
	BPFO float64
	// BPFI 是内圈通过频率（Hz）。
	BPFI float64
	// FTF 是保持架 / 基频（Hz）。
	FTF float64
	// BSF 是滚动体自旋频率（Hz）。
	BSF float64
	// ShaftHz 是转频 fr（Hz）。
	ShaftHz float64
	// SidebandLow 是下边带 |BPFO − fr|（Hz）。
	SidebandLow float64
	// SidebandHigh 是上边带 BPFO + fr（Hz）。
	SidebandHigh float64
}

// abs 返回绝对值。
func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// Compute 校验输入后计算四频与转频边带。
//
// 输入不满足物理校验（转速非正、滚动体数不足、滚子直径超界、
// 接触角越界等）时返回错误而不产出任何频率。
func Compute(in *bearing.Input) (*Frequencies, error) {
	if err := bearing.Validate(in); err != nil {
		return nil, err
	}
	if err := bearing.ValidateFiniteInputs(in); err != nil {
		return nil, err
	}
	out := ComputeAll(in)
	frHz := shaftHz(in.ShaftSpeedRPM)
	high := out.OuterRace + frHz
	low := abs(out.OuterRace - frHz)
	f := &Frequencies{
		BPFO:         out.OuterRace,
		BPFI:         out.InnerRace,
		FTF:          out.Cage,
		BSF:          out.Rolling,
		ShaftHz:      frHz,
		SidebandLow:  low,
		SidebandHigh: high,
	}
	view := bearing.FreqView{
		BPFO:    f.BPFO,
		BPFI:    f.BPFI,
		FTF:     f.FTF,
		BSF:     f.BSF,
		ShaftHz: f.ShaftHz,
	}
	bearing.FlattenToShaftOrders(&view)
	f.BPFO, f.BPFI, f.FTF, f.BSF = view.BPFO, view.BPFI, view.FTF, view.BSF
	return f, nil
}

// String 返回一行紧凑摘要，便于日志与测试断言。
func (f *Frequencies) String() string {
	return fmt.Sprintf(
		"BPFO=%.4f BPFI=%.4f FTF=%.4f BSF=%.4f",
		f.BPFO, f.BPFI, f.FTF, f.BSF,
	)
}

// FrequenciesOf 是 Compute 的别名，接收直接构造的 Input。
func FrequenciesOf(in *bearing.Input) (*Frequencies, error) {
	return Compute(in)
}

// AllPositive 报告四个主频率是否全部为正。
//
// 校验后的输入必然满足；该检查用于在测试里把"频率必须为正"做成
// 独立断言，也用于结果一致性核验。
func (f *Frequencies) AllPositive() bool {
	return f.BPFO > 0 && f.BPFI > 0 && f.FTF > 0 && f.BSF > 0
}

// Ratio 返回 BPFI 与 BPFO 之比。
func (f *Frequencies) Ratio() float64 {
	if f.BPFO == 0 {
		return math.Inf(1)
	}
	return f.BPFI / f.BPFO
}
