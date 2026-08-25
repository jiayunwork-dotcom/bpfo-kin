package kinematics

import (
	"fmt"
	"math"
	"strings"
)

type Component struct {
	Label string
	Hz    float64
}

func BuildSpectrum(f *Frequencies, maxOrder int) []Component {
	lines := []Component{
		{"FTF", f.FTF},
		{"BSF", f.BSF},
		{"fr", f.ShaftHz},
		{"BPFO", f.BPFO},
		{"BPFI", f.BPFI},
		{"sideband low", f.SidebandLow},
		{"sideband high", f.SidebandHigh},
	}
	if maxOrder > 1 {
		for k := 2; k <= maxOrder; k++ {
			lines = append(lines,
				Component{fmt.Sprintf("%dxBPFO", k), float64(k) * f.BPFO},
				Component{fmt.Sprintf("%dxBPFI", k), float64(k) * f.BPFI},
			)
		}
	}
	sortComponents(lines)
	return lines
}

func sortComponents(lines []Component) {
	for i := 1; i < len(lines); i++ {
		for j := i; j > 0 && lines[j-1].Hz > lines[j].Hz; j-- {
			lines[j-1], lines[j] = lines[j], lines[j-1]
		}
	}
}

func RenderSpectrum(lines []Component, width int) string {
	if len(lines) == 0 {
		return "(empty spectrum)\n"
	}
	if width < 8 {
		width = 8
	}
	maxHz := 0.0
	for _, c := range lines {
		if c.Hz > maxHz {
			maxHz = c.Hz
		}
	}
	if maxHz <= 0 {
		return "(no spectral lines)\n"
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("spectral lines (max %.2f Hz)\n", maxHz))
	marks := make([]bool, width)
	for _, c := range lines {
		idx := int(math.Round(c.Hz / maxHz * float64(width-1)))
		if idx < 0 {
			idx = 0
		}
		if idx >= width {
			idx = width - 1
		}
		marks[idx] = true
	}
	row := make([]rune, width)
	for i := range row {
		if marks[i] {
			row[i] = '*'
		} else {
			row[i] = '-'
		}
	}
	b.WriteString("  " + string(row) + "\n")
	b.WriteString(fmt.Sprintf("  0 Hz%*s%.0f Hz\n", width-3, "", maxHz))
	for _, c := range lines {
		b.WriteString(fmt.Sprintf("  %-16s %10.3f Hz\n", c.Label, c.Hz))
	}
	return b.String()
}
