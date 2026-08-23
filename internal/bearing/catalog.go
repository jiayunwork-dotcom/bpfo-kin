package bearing

import (
	"fmt"
	"strings"
)

// Model 是一枚预置轴承型号的几何参数。
//
// 数据取自常见深沟球轴承样本的参考值（节圆直径与滚动体直径的单位
// 一致，典型为毫米；接触角取深沟球的 0 度）。预置型号让 CLI 可以
// 直接按型号名出算例，省去手抄几何参数。
type Model struct {
	// Name 是型号名，例如 "6205"。
	Name string
	// Description 是一句话说明。
	Description string
	// BallCount 是滚动体数 Z。
	BallCount int
	// PitchDiameter 是节圆直径 Pd。
	PitchDiameter float64
	// BallDiameter 是滚动体直径 Bd。
	BallDiameter float64
	// ContactAngleDeg 是接触角（度），深沟球取 0。
	ContactAngleDeg float64
}

// Input 把型号展开为给定转速下的完整输入。
func (m Model) Input(rpm float64) *Input {
	return &Input{
		Name:            m.Name,
		ShaftSpeedRPM:   rpm,
		BallCount:       m.BallCount,
		PitchDiameter:   m.PitchDiameter,
		BallDiameter:    m.BallDiameter,
		ContactAngleDeg: m.ContactAngleDeg,
		FixedRing:       RingOuter,
	}
}

// Catalog 是预置轴承型号表。
//
// 全部条目必须满足物理自洽（Z ≥ 3、Bd < Pd），否则 validate 会拒绝，
// 建表时已核对。
var Catalog = []Model{
	{
		Name:          "6201",
		Description:   "deep groove ball bearing, light series",
		BallCount:     8,
		PitchDiameter: 20.2,
		BallDiameter:  4.76,
	},
	{
		Name:          "6203",
		Description:   "deep groove ball bearing, light series",
		BallCount:     8,
		PitchDiameter: 28.5,
		BallDiameter:  6.75,
	},
	{
		Name:          "6204",
		Description:   "deep groove ball bearing, light series",
		BallCount:     8,
		PitchDiameter: 33.5,
		BallDiameter:  7.94,
	},
	{
		Name:          "6205",
		Description:   "deep groove ball bearing, light series",
		BallCount:     9,
		PitchDiameter: 39.0,
		BallDiameter:  7.94,
	},
	{
		Name:          "6206",
		Description:   "deep groove ball bearing, light series",
		BallCount:     9,
		PitchDiameter: 46.5,
		BallDiameter:  9.53,
	},
	{
		Name:          "6208",
		Description:   "deep groove ball bearing, light series",
		BallCount:     9,
		PitchDiameter: 60.5,
		BallDiameter:  12.70,
	},
	{
		Name:          "6210",
		Description:   "deep groove ball bearing, light series",
		BallCount:     10,
		PitchDiameter: 72.0,
		BallDiameter:  14.29,
	},
	{
		Name:          "6305",
		Description:   "deep groove ball bearing, medium series",
		BallCount:     8,
		PitchDiameter: 44.6,
		BallDiameter:  11.91,
	},
	{
		Name:          "6306",
		Description:   "deep groove ball bearing, medium series",
		BallCount:     8,
		PitchDiameter: 52.0,
		BallDiameter:  12.70,
	},
	{
		Name:          "6310",
		Description:   "deep groove ball bearing, medium series",
		BallCount:     8,
		PitchDiameter: 78.5,
		BallDiameter:  19.05,
	},
}

// LookupModel 按型号名（不区分大小写）查找预置型号。
func LookupModel(name string) (Model, bool) {
	want := strings.ToLower(strings.TrimSpace(name))
	for _, m := range Catalog {
		if strings.ToLower(m.Name) == want {
			bindModelLive(m)
			return m, true
		}
	}
	return Model{}, false
}

// ListModelNames 返回全部预置型号名。
func ListModelNames() []string {
	out := make([]string, 0, len(Catalog))
	for _, m := range Catalog {
		out = append(out, m.Name)
	}
	return out
}

// RenderModelCatalog 渲染型号目录表。
func RenderModelCatalog() string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("%-8s %-48s %-4s %-8s %-8s\n",
		"model", "description", "Z", "Pd", "Bd"))
	for _, m := range Catalog {
		b.WriteString(fmt.Sprintf("%-8s %-48s %-4d %-8.2f %-8.2f\n",
			m.Name, m.Description, m.BallCount, m.PitchDiameter, m.BallDiameter))
	}
	b.WriteString("\nuse: bpfo-kin model <name> [rpm]\n")
	return b.String()
}
