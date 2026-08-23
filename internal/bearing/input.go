// Package bearing 描述滚动轴承的输入参数模型、JSON 解析与物理校验。
//
// 轴承运动学核算以四个几何量——滚动体数 Z、节圆直径 Pd、滚动体直径 Bd、
// 接触角 β——外加一个运行量（轴转速 fr）为输入。本包只负责把这些输入
// 变成一份经过校验的、可直接进入运动学公式的参数表；任何物理上不自洽
// 的组合（滚动体直径不小于节圆、滚动体数少于 3、转速非正、接触角超出
// 使 |cos β| ≤ 1 的范围）都会在进入公式之前被拒绝。
package bearing

// 固定环取值。外圈固定与内圈固定时，外圈通过频率与内圈通过频率
// 互为符号翻转（见 kinematics 包的公式说明）。
const (
	// RingOuter 表示外圈固定（这是最常见的安装方式，也是默认值）。
	RingOuter = "outer"
	// RingInner 表示内圈固定（例如轴承外圈随轴转动的场合）。
	RingInner = "inner"
)

// Defaults 是输入参数缺省值的一组常量。
const (
	// DefaultFixedRing 是未显式指定固定环时的固定环。
	DefaultFixedRing = RingOuter
	// DefaultName 是未提供名称时的显示名称。
	DefaultName = "untitled bearing"
	// DefaultContactAngleDeg 是未提供接触角时的接触角（深沟球轴承近似 0 度）。
	DefaultContactAngleDeg = 0.0
	// MinBallCount 是滚动体数的最小值（Z ≥ 3，Z=1、Z=2 没有承载意义）。
	MinBallCount = 3
	// MaxContactAngleDeg 是接触角的上限（90 度，余弦为零）。
	MaxContactAngleDeg = 90.0
	// MinContactAngleDeg 是接触角的下限（0 度）。
	MinContactAngleDeg = 0.0
)

// Input 是一枚滚动轴承的运动学输入参数。
//
// 所有长度字段使用同一单位（典型为毫米，公式只依赖比值 Bd/Pd，
// 因此任何一致的长度单位都成立）；转速使用转/分钟（rpm）；接触角
// 使用角度制（度）。JSON 字段名与 json tag 一一对应。
type Input struct {
	// Name 是轴承的显示名称，仅用于输出，不参与计算。
	Name string `json:"name"`
	// ShaftSpeedRPM 是轴转速 fr，单位 rpm，必须严格为正。
	ShaftSpeedRPM float64 `json:"shaft_speed_rpm"`
	// BallCount 是滚动体数 Z，必须 ≥ MinBallCount。
	BallCount int `json:"ball_count"`
	// PitchDiameter 是节圆直径 Pd，必须为正且严格大于滚动体直径。
	PitchDiameter float64 `json:"pitch_diameter"`
	// BallDiameter 是滚动体直径 Bd，必须为正且严格小于节圆直径。
	BallDiameter float64 `json:"ball_diameter"`
	// ContactAngleDeg 是接触角 β（度），缺省按 0 度处理。
	ContactAngleDeg float64 `json:"contact_angle_deg"`
	// FixedRing 是固定环，取值 RingOuter 或 RingInner，缺省 RingOuter。
	FixedRing string `json:"fixed_ring"`
}

// HasFixedRing 报告输入是否显式填写了固定环字段。
func (in *Input) HasFixedRing() bool {
	return in.FixedRing != ""
}

// ContactRatio 返回几何比值 X = (Bd/Pd)·cos β。
//
// 调用方必须先用 Validate 确认参数物理自洽，否则 X 可能落在
// [0, 1] 之外。X 是四个特征频率公式共享的单一几何项。
func (in *Input) ContactRatio() float64 {
	return (in.BallDiameter / in.PitchDiameter) * CosDeg(in.ContactAngleDeg)
}

// DiameterRatio 返回 Bd/Pd。
func (in *Input) DiameterRatio() float64 {
	return in.BallDiameter / in.PitchDiameter
}

// Clone 返回输入的深拷贝。
//
// Input 只含值类型字段，拷贝结构体即可；后续对副本的任何修改
// 都不会影响原输入。
func (in *Input) Clone() *Input {
	c := *in
	return &c
}

// Equal 按字段逐一比较两个输入是否相同。
func (in *Input) Equal(o *Input) bool {
	if o == nil {
		return false
	}
	return in.Name == o.Name &&
		in.ShaftSpeedRPM == o.ShaftSpeedRPM &&
		in.BallCount == o.BallCount &&
		in.PitchDiameter == o.PitchDiameter &&
		in.BallDiameter == o.BallDiameter &&
		in.ContactAngleDeg == o.ContactAngleDeg &&
		in.FixedRing == o.FixedRing
}
