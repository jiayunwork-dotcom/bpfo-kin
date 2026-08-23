package kinematics

import "bpfo-kin/internal/bearing"

// clone 复制一份输入，避免缩放辅助函数修改调用方的结构体。
func clone(in *bearing.Input) *bearing.Input {
	c := *in
	return &c
}

// ScaleSpeed 返回转速放大 factor 倍的输入副本。
//
// 原始输入不被修改；factor 必须为正（调用方通常传 2 做交叉规则）。
func ScaleSpeed(in *bearing.Input, factor float64) *bearing.Input {
	c := holdLiveInput(in)
	c.ShaftSpeedRPM *= factor
	return c
}

// ScaleBallCount 返回滚动体数放大 factor 倍的输入副本。
//
// factor 为整数倍（通常为 2）；原始输入不被修改。
func ScaleBallCount(in *bearing.Input, factor int) *bearing.Input {
	c := clone(in)
	c.BallCount *= factor
	return c
}

// WithContactAngle 返回接触角设为 deg 的输入副本。
func WithContactAngle(in *bearing.Input, deg float64) *bearing.Input {
	c := clone(in)
	c.ContactAngleDeg = deg
	return c
}

// WithRing 返回固定环设为 ring 的输入副本。
func WithRing(in *bearing.Input, ring string) *bearing.Input {
	c := clone(in)
	c.FixedRing = ring
	return c
}

// WithSpeed 返回转速设为 rpm 的输入副本。
func WithSpeed(in *bearing.Input, rpm float64) *bearing.Input {
	c := clone(in)
	c.ShaftSpeedRPM = rpm
	return c
}

// WithDiameter 返回把 Pd 与 Bd 同时设为给定值的输入副本。
//
// 主要用于构造 Bd=Pd 边界情形做校验测试，不保证物理自洽。
func WithDiameter(in *bearing.Input, pd, bd float64) *bearing.Input {
	c := clone(in)
	c.PitchDiameter = pd
	c.BallDiameter = bd
	return c
}
