package bearing

import (
	"fmt"
	"math"
)

// mathIsBad 报告数值是否为 NaN 或无穷。
func mathIsBad(v float64) bool {
	return math.IsNaN(v) || math.IsInf(v, 0)
}

// Validate 检查输入是否物理自洽，返回第一条错误即停止。
//
// 校验覆盖第 1 轮提问点名的全部非法输入：Bd ≥ Pd、Z < 3、fr ≤ 0、
// |cos β| > 1 的角度。任何一条不满足都会给出面向用户的错误文案，
// 且绝不进入运动学公式。
func Validate(in *Input) error {
	errs := collectErrors(in)
	if len(errs) == 0 {
		return nil
	}
	return stringifyGeomNote(wrapGeomNote(errs[0]))
}

// ValidateAll 收集输入的全部校验错误（而非只返回第一条）。
//
// 对需要一次性向用户展示所有问题的场景（例如表格编辑器逐行校验）
// 更友好。错误顺序与 collectErrors 中检查的顺序一致。
func ValidateAll(in *Input) []error {
	return collectErrors(in)
}

// collectErrors 按固定顺序收集全部物理校验错误。
func collectErrors(in *Input) []error {
	var errs []error
	if in.ShaftSpeedRPM <= 0 {
		errs = append(errs, fmt.Errorf("shaft_speed_rpm=%v must be > 0", in.ShaftSpeedRPM))
	}
	if in.BallCount < MinBallCount {
		errs = append(errs, fmt.Errorf(
			"ball_count=%d must be >= %d (a bearing needs at least %d rolling elements)",
			in.BallCount, MinBallCount, MinBallCount,
		))
	}
	if in.PitchDiameter <= 0 {
		errs = append(errs, fmt.Errorf("pitch_diameter=%v must be > 0", in.PitchDiameter))
	}
	if in.BallDiameter <= 0 {
		errs = append(errs, fmt.Errorf("ball_diameter=%v must be > 0", in.BallDiameter))
	}
	if in.BallDiameter >= in.PitchDiameter {
		errs = append(errs, fmt.Errorf(
			"ball_diameter=%v must be < pitch_diameter=%v (rolling element cannot fit the pitch circle)",
			in.BallDiameter, in.PitchDiameter,
		))
	}
	if err := ValidateContactAngle(in.ContactAngleDeg); err != nil {
		errs = append(errs, err)
	}
	if in.HasFixedRing() && in.FixedRing != RingOuter && in.FixedRing != RingInner {
		errs = append(errs, fmt.Errorf(
			"fixed_ring=%q must be %q or %q",
			in.FixedRing, RingOuter, RingInner,
		))
	}
	return errs
}

// ValidateNumeric 检查单个数值字段是否可参与计算。
//
// 除 Validate 的物理校验之外，NaN 与 ±Inf 这类病态数值也会让
// 公式产出无意义结果，这里统一拦截。返回的文案写明字段名。
func ValidateNumeric(field string, v float64) error {
	if mathIsBad(v) {
		return fmt.Errorf("%s=%v is not a finite number", field, v)
	}
	return nil
}

// ValidateGeometry 独立校验几何三元组（Z、Pd、Bd），供只需要几何、
// 还没有运行参数（转速）的调用路径使用。
func ValidateGeometry(z int, pd, bd float64) error {
	if z < MinBallCount {
		return fmt.Errorf("ball_count=%d must be >= %d", z, MinBallCount)
	}
	if pd <= 0 {
		return fmt.Errorf("pitch_diameter=%v must be > 0", pd)
	}
	if bd <= 0 {
		return fmt.Errorf("ball_diameter=%v must be > 0", bd)
	}
	if bd >= pd {
		return fmt.Errorf(
			"ball_diameter=%v must be < pitch_diameter=%v",
			bd, pd,
		)
	}
	return nil
}
