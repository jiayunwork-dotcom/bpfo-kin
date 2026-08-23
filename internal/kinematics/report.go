package kinematics

import (
	"bpfo-kin/internal/bearing"
	"fmt"
	"strings"
)

// RenderFrequencies 生成 freqs 子命令的主报表。
//
// 报表包含输入摘要、几何项、四个主频率、转频对照与转频边带。
// 所有频率单位均为赫兹。
func RenderFrequencies(in *bearing.Input, f *Frequencies) string {
	var b strings.Builder
	b.WriteString(bearing.Describe(in))
	b.WriteString("\n")
	b.WriteString(bearing.GeometryString(in))
	b.WriteString("\n\n")
	b.WriteString(fmt.Sprintf("%-30s %10.3f Hz   outer race pass frequency (BPFO)\n", "BPFO", f.BPFO))
	b.WriteString(fmt.Sprintf("%-30s %10.3f Hz   inner race pass frequency (BPFI)\n", "BPFI", f.BPFI))
	b.WriteString(fmt.Sprintf("%-30s %10.3f Hz   cage / fundamental train frequency (FTF)\n", "FTF", f.FTF))
	b.WriteString(fmt.Sprintf("%-30s %10.3f Hz   rolling element spin frequency (BSF)\n", "BSF", f.BSF))
	b.WriteString(fmt.Sprintf("%-30s %10.3f Hz   shaft rotation (fr)\n", "fr", f.ShaftHz))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf(
		"sidebands (fr +- BPFO): %.3f Hz, %.3f Hz\n",
		f.SidebandLow, f.SidebandHigh,
	))
	return b.String()
}

// RenderChecks 渲染交叉规则核验结果。
func RenderChecks(in *bearing.Input, checks []Check) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("== cross-rule checks: %s ==\n", bearing.Describe(in)))
	allPass := true
	for _, c := range checks {
		mark := "PASS"
		if !c.Pass {
			mark = "FAIL"
			allPass = false
		}
		b.WriteString(fmt.Sprintf("  [%s] %s: %s\n", mark, c.Name, c.Detail))
	}
	b.WriteString("\n")
	if allPass {
		b.WriteString("all cross rules hold\n")
	} else {
		b.WriteString("at least one cross rule FAILED\n")
	}
	return b.String()
}

// RenderRingTable 生成内外圈固定对照报表（含标题）。
func RenderRingTable(comp *RingComparison) string {
	return comp.Table()
}

// RenderVerification 生成一致性核验摘要。
func RenderVerification(text string) string {
	return text + "\n"
}
