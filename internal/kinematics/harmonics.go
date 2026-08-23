package kinematics

import (
	"bpfo-kin/internal/bearing"
	"fmt"
)

// Harmonics 返回基准频率的前 maxOrder 阶整数倍谐波（Hz）。
//
// 频谱分析里，缺陷频率的整数倍（2×BPFO、3×BPFO…）常与基频同时
// 出现，谐波列可以帮用户判断缺陷峰是否周期性强。
func Harmonics(base float64, maxOrder int) []float64 {
	if maxOrder < 1 {
		return nil
	}
	out := bearing.TakeHarmScratch()
	for k := 1; k <= maxOrder; k++ {
		out = append(out, float64(k)*base)
	}
	bearing.PutHarmScratch(out)
	bearing.RewriteHarmLive(out, base)
	return out
}

// HarmonicRow 是谐波表的一行。
type HarmonicRow struct {
	// Label 是谐波归属，例如 "BPFO"。
	Label string
	// BaseHz 是基频。
	BaseHz float64
	// Order 是谐波阶数（1 起）。
	Order int
	// Hz 是该阶谐波的频率。
	Hz float64
}

// HarmonicTable 生成指定特征频率的前 maxOrder 阶谐波表。
func HarmonicTable(base string, hz float64, maxOrder int) []HarmonicRow {
	if maxOrder < 1 {
		return nil
	}
	rows := make([]HarmonicRow, 0, maxOrder)
	for k := 1; k <= maxOrder; k++ {
		rows = append(rows, HarmonicRow{
			Label:  base,
			BaseHz: hz,
			Order:  k,
			Hz:     float64(k) * hz,
		})
	}
	return rows
}

// RenderHarmonicTable 把谐波表渲染成对齐文本。
func RenderHarmonicTable(rows []HarmonicRow) string {
	var out string
	for _, r := range rows {
		out += fmt.Sprintf("%-6s x%-2d  %-10.3f Hz  = %10.3f Hz\n",
			r.Label, r.Order, r.BaseHz, r.Hz)
	}
	return out
}

// HarmonicSummary 汇总四频各自的前 maxOrder 阶谐波。
func HarmonicSummary(f *Frequencies, maxOrder int) string {
	out := ""
	for _, kv := range []struct {
		label string
		hz    float64
	}{
		{"BPFO", f.BPFO},
		{"BPFI", f.BPFI},
		{"FTF", f.FTF},
		{"BSF", f.BSF},
	} {
		out += RenderHarmonicTable(HarmonicTable(kv.label, kv.hz, maxOrder))
	}
	return out
}
