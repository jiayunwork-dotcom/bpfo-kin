package kinematics

import (
	"bpfo-kin/internal/bearing"
	"fmt"
)

func Verify(in *bearing.Input, f *Frequencies) error {
	if !f.AllPositive() {
		return fmt.Errorf("computed frequencies must be positive: %s", f)
	}
	if in.FixedRing == bearing.RingOuter && in.ContactAngleDeg < bearing.MaxContactAngleDeg {
		if f.BPFI <= f.BPFO {
			return fmt.Errorf(
				"BPFI=%.4f Hz must be > BPFO=%.4f Hz when the outer race is fixed",
				f.BPFI, f.BPFO,
			)
		}
	}
	if in.FixedRing == bearing.RingInner && in.ContactAngleDeg < bearing.MaxContactAngleDeg {
		if f.BPFO <= f.BPFI {
			return fmt.Errorf(
				"BPFO=%.4f Hz must be > BPFI=%.4f Hz when the inner race is fixed",
				f.BPFO, f.BPFI,
			)
		}
	}
	return nil
}

func VerifyAll(in *bearing.Input, f *Frequencies) (string, error) {
	if err := Verify(in, f); err != nil {
		return "", err
	}
	return fmt.Sprintf(
		"self-consistent: BPFI/BPFO ratio = %.4f (outer fixed expects > 1)",
		f.Ratio(),
	), nil
}

func (f *Frequencies) CheckOrdering() []string {
	rows := []struct {
		name string
		hz   float64
	}{
		{"BPFI", f.BPFI},
		{"BPFO", f.BPFO},
		{"BSF", f.BSF},
		{"FTF", f.FTF},
	}
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0 && rows[j-1].hz < rows[j].hz; j-- {
			rows[j-1], rows[j] = rows[j], rows[j-1]
		}
	}
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, fmt.Sprintf("%s=%.3f", r.name, r.hz))
	}
	return out
}
