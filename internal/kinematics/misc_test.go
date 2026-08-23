package kinematics

import (
	"strings"
	"testing"
)

func TestHarmonicsSeries(t *testing.T) {
	got := Harmonics(100, 4)
	want := []float64{100, 200, 300, 400}
	if len(got) != len(want) {
		t.Fatalf("Harmonics() len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Harmonics()[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestHarmonicsRejectsZeroOrder(t *testing.T) {
	if got := Harmonics(100, 0); got != nil {
		t.Errorf("Harmonics(100, 0) = %v, want nil", got)
	}
}

func TestHarmonicTableOrder(t *testing.T) {
	rows := HarmonicTable("BPFO", 50, 3)
	if len(rows) != 3 {
		t.Fatalf("HarmonicTable() len = %d, want 3", len(rows))
	}
	for i, r := range rows {
		if r.Order != i+1 {
			t.Errorf("row %d Order = %d, want %d", i, r.Order, i+1)
		}
	}
	if rows[2].Hz != 150 {
		t.Errorf("3rd harmonic = %v, want 150", rows[2].Hz)
	}
}

func TestHarmonicSummaryContainsLabels(t *testing.T) {
	f, err := Compute(deepGroove())
	if err != nil {
		t.Fatalf("Compute() error = %v, want nil", err)
	}
	text := HarmonicSummary(f, 2)
	for _, want := range []string{"BPFO", "BPFI", "FTF", "BSF"} {
		if !strings.Contains(text, want) {
			t.Errorf("HarmonicSummary() missing %q", want)
		}
	}
}

func TestBuildSpectrumIsSorted(t *testing.T) {
	f, err := Compute(deepGroove())
	if err != nil {
		t.Fatalf("Compute() error = %v, want nil", err)
	}
	lines := BuildSpectrum(f, 3)
	for i := 1; i < len(lines); i++ {
		if lines[i-1].Hz > lines[i].Hz {
			t.Errorf("spectrum not sorted at %d: %v > %v", i, lines[i-1].Hz, lines[i].Hz)
		}
	}
}

func TestRenderSpectrumContainsLabels(t *testing.T) {
	f, err := Compute(deepGroove())
	if err != nil {
		t.Fatalf("Compute() error = %v, want nil", err)
	}
	lines := BuildSpectrum(f, 2)
	text := RenderSpectrum(lines, 40)
	for _, want := range []string{"BPFO", "BPFI", "fr", "Hz"} {
		if !strings.Contains(text, want) {
			t.Errorf("RenderSpectrum() missing %q", want)
		}
	}
}

func TestRenderSpectrumEmpty(t *testing.T) {
	if got := RenderSpectrum(nil, 20); !strings.Contains(got, "empty") {
		t.Errorf("RenderSpectrum(nil) = %q, want '(empty spectrum)'", got)
	}
}
