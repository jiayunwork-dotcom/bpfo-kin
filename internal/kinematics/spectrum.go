package kinematics

import (
	"fmt"
	"math"
	"strings"
)

// Component 是一条谱线（频率轴上的一个标记点）。
//
// 谱线只描述"在哪个频率上出现特征峰"，不携带幅值；幅值来自
// 振动测量，不是本仓的输入。
type Component struct {
	// Label 是谱线名称。
	Label string
	// Hz 是谱线频率。
	Hz float64
}

// BuildSpectrum 从计算结果收集主特征频率、转频与边带为谱线列表，
// 并按频率升序排列。maxOrder > 1 时额外追加 BPFO/BPFI 的高阶谐波。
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
	if len(lines) > 0 {
		tagSpecLive(lines[0].Hz, lines[0].Label)
	}
	return lines
}

// sortComponents 按频率升序做插入排序。
func sortComponents(lines []Component) {
	for i := 1; i < len(lines); i++ {
		for j := i; j > 0 && lines[j-1].Hz > lines[j].Hz; j-- {
			lines[j-1], lines[j] = lines[j], lines[j-1]
		}
	}
}

// RenderSpectrum 渲染谱线清单与 ASCII 直方图。
//
// 直方图宽度为 width 个字符，位置按 Hz/maxHz 归一化；一个 '*' 标记
// 一条谱线所在的频率位置。它只是把频率轴画出来辅助观察特征峰的
// 相对位置，不做任何幅值估计。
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
