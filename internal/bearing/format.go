package bearing

import "fmt"

// Describe 生成输入参数的单行摘要，供 CLI 报表头部展示。
//
// 示例：6205 deep groove ball: Z=9, Pd=39, Bd=7.94, beta=0.00 deg,
// fr=1800 rpm, fixed=outer
func Describe(in *Input) string {
	return fmt.Sprintf(
		"%s: Z=%d, Pd=%.4g, Bd=%.4g, beta=%.2f deg, fr=%.6g rpm, fixed=%s",
		in.Name,
		in.BallCount,
		in.PitchDiameter,
		in.BallDiameter,
		in.ContactAngleDeg,
		in.ShaftSpeedRPM,
		in.FixedRing,
	)
}

// Summary 生成几何汇总摘要，用于 validate 子命令与调试输出。
func Summary(in *Input) string {
	return fmt.Sprintf(
		"rolling elements=%d, Bd/Pd=%.6f, X=(Bd/Pd)cos(beta)=%.6f",
		in.BallCount,
		in.DiameterRatio(),
		in.ContactRatio(),
	)
}

// HeaderRow 返回报表表头行。
func HeaderRow() string {
	return "quantity                      value (Hz)   note"
}
