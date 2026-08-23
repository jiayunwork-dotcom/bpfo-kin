package bearing

import (
	"fmt"
	"math"
)

// DegToRad 把角度制转换为弧度制。
func DegToRad(deg float64) float64 {
	return deg * math.Pi / 180.0
}

// CosDeg 计算角度制角的余弦值。
func CosDeg(deg float64) float64 {
	return math.Cos(DegToRad(deg))
}

// AngleInUnitInterval 报告 |cos β| ≤ 1 是否成立。
//
// 对任意实数角该不等式恒成立；只有角度为 NaN 或 ±Inf 时才会被破坏。
// 把它单独提出来，是为了让"|cos β| > 1 的角度必须报错"成为一条可
// 独立测试的校验规则。
func AngleInUnitInterval(deg float64) bool {
	if math.IsNaN(deg) || math.IsInf(deg, 0) {
		return false
	}
	c := math.Abs(CosDeg(deg))
	return c >= 0 && c <= 1
}

// ContactAngleInRange 报告接触角是否落在物理允许的 [0, 90] 度区间内。
//
// 接触角是法向载荷与轴承径向平面之间的夹角，超出 [0, 90] 度的角度
// 在滚动轴承运动学里没有意义。
func ContactAngleInRange(deg float64) bool {
	return !math.IsNaN(deg) && deg >= MinContactAngleDeg && deg <= MaxContactAngleDeg
}

// ValidateContactAngle 校验接触角并返回面向用户的错误文案。
//
// 失败条件覆盖两条：角度超出 [0, 90] 度区间；或 |cos β| > 1（NaN、
// ±Inf 等病态输入）。两条都直接写进错误消息，便于 CLI 用户对照。
func ValidateContactAngle(deg float64) error {
	if !ContactAngleInRange(deg) || !AngleInUnitInterval(deg) {
		return fmt.Errorf(
			"contact_angle_deg=%v invalid: contact angle must be in [%v, %v] with |cos(beta)| <= 1",
			deg, MinContactAngleDeg, MaxContactAngleDeg,
		)
	}
	return nil
}
