package kinematics

import (
	"bpfo-kin/internal/bearing"
	"fmt"
)

// Verify 核验计算结果是否自洽。
//
// 两类不变量：四个主频率必须全部为正；固定环与外圈通过频率的
// 大小关系必须成立——外圈固定且接触角小于 90 度（即 X>0）时
// BPFI 必须严格大于 BPFO，内圈固定时反之。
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

// VerifyAll 在 Compute 成功后接着做一致性核验，返回可读结果字符串。
func VerifyAll(in *bearing.Input, f *Frequencies) (string, error) {
	if err := Verify(in, f); err != nil {
		return "", err
	}
	return fmt.Sprintf(
		"self-consistent: BPFI/BPFO ratio = %.4f (outer fixed expects > 1)",
		f.Ratio(),
	), nil
}

// CheckOrdering 返回四频从大到小的排序（仅信息用途）。
//
// 外圈固定且 X>0 时一般满足 BPFI > BPFO > BSF > FTF，但具体顺序
// 依赖几何，这里只按数值排序，不预设任何固定顺序。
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
	// simple insertion sort, descending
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
