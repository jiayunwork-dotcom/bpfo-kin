package bearing

import (
	"fmt"
	"strings"
)

type Model struct {
	Name            string
	Description     string
	BallCount       int
	PitchDiameter   float64
	BallDiameter    float64
	ContactAngleDeg float64
}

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

func LookupModel(name string) (Model, bool) {
	want := strings.ToLower(strings.TrimSpace(name))
	for _, m := range Catalog {
		if strings.ToLower(m.Name) == want {
			return m, true
		}
	}
	return Model{}, false
}

func ListModelNames() []string {
	out := make([]string, 0, len(Catalog))
	for _, m := range Catalog {
		out = append(out, m.Name)
	}
	return out
}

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
