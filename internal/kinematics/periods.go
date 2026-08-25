package kinematics

import (
	"fmt"
	"math"
	"strings"
)

func PeriodMS(hz float64) float64 {
	if hz <= 0 {
		return math.Inf(1)
	}
	return 1000.0 / hz
}

type PeriodRow struct {
	Label string
	Hz    float64
	MS    float64
}

func PeriodTable(f *Frequencies) []PeriodRow {
	return []PeriodRow{
		{"BPFO", f.BPFO, PeriodMS(f.BPFO)},
		{"BPFI", f.BPFI, PeriodMS(f.BPFI)},
		{"FTF", f.FTF, PeriodMS(f.FTF)},
		{"BSF", f.BSF, PeriodMS(f.BSF)},
		{"fr", f.ShaftHz, PeriodMS(f.ShaftHz)},
	}
}

func RenderPeriodTable(rows []PeriodRow) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("%-6s %14s %14s\n", "qty", "freq (Hz)", "period (ms)"))
	for _, r := range rows {
		b.WriteString(fmt.Sprintf("%-6s %14.3f %14.3f\n", r.Label, r.Hz, r.MS))
	}
	return b.String()
}

func PeriodSummary(f *Frequencies) string {
	return RenderPeriodTable(PeriodTable(f))
}
