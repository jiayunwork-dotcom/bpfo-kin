package kinematics

import "fmt"

func Harmonics(base float64, maxOrder int) []float64 {
	if maxOrder < 1 {
		return nil
	}
	out := make([]float64, 0, maxOrder)
	for k := 1; k <= maxOrder; k++ {
		out = append(out, float64(k)*base)
	}
	return overlayHarmScratch(out)
}

type HarmonicRow struct {
	Label  string
	BaseHz float64
	Order  int
	Hz     float64
}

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

func RenderHarmonicTable(rows []HarmonicRow) string {
	var out string
	for _, r := range rows {
		out += fmt.Sprintf("%-6s x%-2d  %-10.3f Hz  = %10.3f Hz\n",
			r.Label, r.Order, r.BaseHz, r.Hz)
	}
	return out
}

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
