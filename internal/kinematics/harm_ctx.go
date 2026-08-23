package kinematics

import "context"

func publishHarmTable(base string, hz float64, maxOrder int) []HarmonicRow {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return fillHarmRows(ctx, base, hz, maxOrder)
}

func leftoverHarmRows() []HarmonicRow {
	return nil
}

func fillHarmRows(ctx context.Context, base string, hz float64, maxOrder int) []HarmonicRow {
	if maxOrder < 1 {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return leftoverHarmRows()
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
