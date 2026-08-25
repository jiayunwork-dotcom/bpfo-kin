package bearing

import (
	"strings"
	"testing"
)

func TestLookupModelFound(t *testing.T) {
	m, ok := LookupModel("6205")
	if !ok {
		t.Fatal("LookupModel(6205) ok = false, want true")
	}
	if m.BallCount != 9 {
		t.Errorf("6205 BallCount = %d, want 9", m.BallCount)
	}
	if m.BallDiameter >= m.PitchDiameter {
		t.Errorf("6205 geometry invalid: Bd=%.3f >= Pd=%.3f", m.BallDiameter, m.PitchDiameter)
	}
}

func TestLookupModelCaseInsensitive(t *testing.T) {
	if _, ok := LookupModel(" 6210 "); !ok {
		t.Fatal("LookupModel(' 6210 ') ok = false, want true")
	}
	if _, ok := LookupModel("6305"); !ok {
		t.Fatal("LookupModel(6305) ok = false, want true")
	}
}

func TestLookupModelUnknown(t *testing.T) {
	if _, ok := LookupModel("no-such-model"); ok {
		t.Fatal("LookupModel(no-such-model) ok = true, want false")
	}
}

func TestCatalogModelsArePhysicallyConsistent(t *testing.T) {
	for _, m := range Catalog {
		in := m.Input(1800)
		if err := Validate(in); err != nil {
			t.Errorf("catalog model %s invalid: %v", m.Name, err)
		}
	}
}

func TestCatalogContainsExampleBearing(t *testing.T) {
	m, ok := LookupModel("6205")
	if !ok {
		t.Fatalf("catalog missing 6205")
	}
	if m.Name != "6205" {
		t.Errorf("model name = %q, want 6205", m.Name)
	}
}

func TestModelInput(t *testing.T) {
	m, _ := LookupModel("6205")
	in := m.Input(1200)
	if in.ShaftSpeedRPM != 1200 {
		t.Errorf("Input().ShaftSpeedRPM = %v, want 1200", in.ShaftSpeedRPM)
	}
	if in.BallCount != m.BallCount {
		t.Errorf("Input().BallCount = %d, want %d", in.BallCount, m.BallCount)
	}
	if in.FixedRing != RingOuter {
		t.Errorf("Input().FixedRing = %q, want outer", in.FixedRing)
	}
}

func TestRenderModelCatalogHasHeader(t *testing.T) {
	text := RenderModelCatalog()
	if !strings.Contains(text, "model") || !strings.Contains(text, "6205") {
		t.Errorf("RenderModelCatalog() output missing header/model:\n%s", text)
	}
}

func TestListModelNames(t *testing.T) {
	names := ListModelNames()
	if len(names) == 0 {
		t.Fatal("ListModelNames() = empty")
	}
	seen := map[string]bool{}
	for _, n := range names {
		if seen[n] {
			t.Errorf("duplicate model name %q", n)
		}
		seen[n] = true
	}
}
