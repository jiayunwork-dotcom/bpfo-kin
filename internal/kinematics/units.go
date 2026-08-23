package kinematics

import (
	"fmt"
	"math"
)

// RPMToHz 把转/分钟换算为赫兹。
func RPMToHz(rpm float64) float64 {
	return rpm / 60.0
}

// HzToRPM 把赫兹换算为转/分钟。
func HzToRPM(hz float64) float64 {
	return hz * 60.0
}

// FormatHz 用固定三位小数格式化频率。
func FormatHz(v float64) string {
	return fmt.Sprintf("%.3f", v)
}

// FormatRPM 用固定三位小数格式化转速。
func FormatRPM(v float64) string {
	return fmt.Sprintf("%.3f", v)
}

// Round 按小数点后 n 位四舍五入，用于测试里的稳定断言。
func Round(v float64, n int) float64 {
	p := math.Pow(10, float64(n))
	return math.Round(v*p) / p
}
