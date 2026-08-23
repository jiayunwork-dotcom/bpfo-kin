package kinematics

import (
	"fmt"
	"math"
	"strings"
)

// PeriodMS 把频率（Hz）换算为周期（毫秒）。
//
// 周期 = 1000 / f。频率非正时返回 +Inf，调用方应避免传入非法频率。
func PeriodMS(hz float64) float64 {
	if hz <= 0 {
		return math.Inf(1)
	}
	return 1000.0 / hz
}

// PeriodRow 是周期表的一行。
type PeriodRow struct {
	// Label 是名称（BPFO/BPFI/FTF/BSF/fr）。
	Label string
	// Hz 是频率。
	Hz float64
	// MS 是周期毫秒数。
	MS float64
}

// PeriodTable 生成四频与转频的周期表。
//
// 缺陷重复周期（两次通过之间的时间间隔）与频率互为倒数，供
// 时域波形对照使用。
func PeriodTable(f *Frequencies) []PeriodRow {
	return []PeriodRow{
		{"BPFO", f.BPFO, PeriodMS(f.BPFO)},
		{"BPFI", f.BPFI, PeriodMS(f.BPFI)},
		{"FTF", f.FTF, PeriodMS(f.FTF)},
		{"BSF", f.BSF, PeriodMS(f.BSF)},
		{"fr", f.ShaftHz, PeriodMS(f.ShaftHz)},
	}
}

// RenderPeriodTable 把周期表渲染成对齐文本。
func RenderPeriodTable(rows []PeriodRow) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("%-6s %14s %14s\n", "qty", "freq (Hz)", "period (ms)"))
	for _, r := range rows {
		b.WriteString(fmt.Sprintf("%-6s %14.3f %14.3f\n", r.Label, r.Hz, r.MS))
	}
	return b.String()
}

// PeriodSummary 生成周期表段落（含标题行）。
func PeriodSummary(f *Frequencies) string {
	return RenderPeriodTable(PeriodTable(f))
}
