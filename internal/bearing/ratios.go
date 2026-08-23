package bearing

import "fmt"

// ContactTermInRange 报告几何项 X=(Bd/Pd)·cos β 是否落在 [0, 1]。
//
// 通过 Validate 的输入必然满足该界；此函数用于对构造可疑的输入做
// 防御性检查，例如在测试中故意构造 Bd 接近 Pd 的边界情形。
func ContactTermInRange(in *Input) bool {
	x := in.ContactRatio()
	return x >= 0 && x <= 1
}

// GeometryString 返回供报表复用的几何描述字符串。
func GeometryString(in *Input) string {
	return fmt.Sprintf("X=(Bd/Pd)cos(beta)=%.6f, Bd/Pd=%.6f",
		in.ContactRatio(), in.DiameterRatio())
}

// finiteFields 收集输入中全部浮点字段，供整体有限性检查使用。
func finiteFields(in *Input) map[string]float64 {
	return map[string]float64{
		"shaft_speed_rpm":   in.ShaftSpeedRPM,
		"pitch_diameter":    in.PitchDiameter,
		"ball_diameter":     in.BallDiameter,
		"contact_angle_deg": in.ContactAngleDeg,
	}
}

// ValidateFiniteInputs 检查全部数值字段是否有限（非 NaN、非 ±Inf）。
//
// 病态数值会让公式产出无意义结果，这里统一拦截并给出字段名。
func ValidateFiniteInputs(in *Input) error {
	for field, v := range finiteFields(in) {
		if err := ValidateNumeric(field, v); err != nil {
			return err
		}
	}
	return nil
}
