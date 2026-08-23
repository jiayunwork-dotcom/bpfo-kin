package kinematics

import (
	"fmt"
	"strings"
)

// ImpulsesPerRevolution 返回四个特征频率除以转频的比值。
//
// 该比值描述"每转一圈，缺陷位置被通过几次"，是诊断中与转速无关
// 的稳定特征量：外圈固定时 BPFO 的每转脉冲数 = (Z/2)(1−X)。
func ImpulsesPerRevolution(f *Frequencies) map[string]float64 {
	return map[string]float64{
		"BPFO": f.BPFO / f.ShaftHz,
		"BPFI": f.BPFI / f.ShaftHz,
		"FTF":  f.FTF / f.ShaftHz,
		"BSF":  f.BSF / f.ShaftHz,
	}
}

// RenderImpulseRatios 把每转脉冲数渲染成对齐文本。
func RenderImpulseRatios(ratios map[string]float64) string {
	var b strings.Builder
	b.WriteString("impulses per revolution (characteristic / shaft fr):\n")
	order := []string{"BPFO", "BPFI", "FTF", "BSF"}
	for _, k := range order {
		b.WriteString(fmt.Sprintf("  %-6s %10.4f\n", k, ratios[k]))
	}
	return b.String()
}

// CheckImpulseRanges 核验每转脉冲数是否落在物理合理区间。
//
// BPFO/BPFI 的每转脉冲数应在 (0, Z) 之间（每转不可能超过滚动体数
// 次通过）；FTF 的在 (0, 1) 之间；BSF 的为正。返回第一条违规错误。
func CheckImpulseRanges(f *Frequencies, z int) error {
	ratios := ImpulsesPerRevolution(f)
	for _, k := range []string{"BPFO", "BPFI"} {
		if ratios[k] <= 0 || ratios[k] >= float64(z) {
			return fmt.Errorf(
				"unexpected %s impulses per revolution: %.4f (must be in (0,%d))",
				k, ratios[k], z,
			)
		}
	}
	if ratios["FTF"] <= 0 || ratios["FTF"] >= 1 {
		return fmt.Errorf(
			"unexpected FTF impulses per revolution: %.4f (must be in (0,1))",
			ratios["FTF"],
		)
	}
	if ratios["BSF"] <= 0 {
		return fmt.Errorf(
			"unexpected BSF impulses per revolution: %.4f (must be positive)",
			ratios["BSF"],
		)
	}
	return nil
}

// RatioSummaryText 生成每转脉冲数段落（含标题行）。
func RatioSummaryText(f *Frequencies) string {
	return RenderImpulseRatios(ImpulsesPerRevolution(f))
}
