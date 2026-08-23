package bearing

import (
	"strings"
	"testing"
)

const validJSON = `{
  "name": "6205 deep groove ball",
  "shaft_speed_rpm": 1800,
  "ball_count": 9,
  "pitch_diameter": 39.0,
  "ball_diameter": 7.94,
  "contact_angle_deg": 0,
  "fixed_ring": "outer"
}`

func TestParseValidJSON(t *testing.T) {
	in, err := ParseJSON([]byte(validJSON))
	if err != nil {
		t.Fatalf("ParseJSON() error = %v, want nil", err)
	}
	if in.BallCount != 9 {
		t.Errorf("BallCount = %d, want 9", in.BallCount)
	}
	if in.ShaftSpeedRPM != 1800 {
		t.Errorf("ShaftSpeedRPM = %v, want 1800", in.ShaftSpeedRPM)
	}
	if in.FixedRing != RingOuter {
		t.Errorf("FixedRing = %q, want %q", in.FixedRing, RingOuter)
	}
}

func TestParseJSONAllowsDefaultRing(t *testing.T) {
	text := strings.Replace(
		validJSON,
		"\"contact_angle_deg\": 0,\n  \"fixed_ring\": \"outer\"\n",
		"\"contact_angle_deg\": 0\n",
		1,
	)
	in, err := ParseJSON([]byte(text))
	if err != nil {
		t.Fatalf("ParseJSON() error = %v, want nil", err)
	}
	if in.FixedRing != "" {
		t.Errorf("FixedRing = %q before defaults, want empty", in.FixedRing)
	}
}

func TestParseRejectsMalformedJSON(t *testing.T) {
	_, err := ParseJSON([]byte(`{"shaft_speed_rpm": 1800,`))
	if err == nil {
		t.Fatal("ParseJSON() error = nil, want non-nil for truncated JSON")
	}
	if got := err.Error(); !strings.Contains(got, "invalid bearing JSON") {
		t.Errorf("ParseJSON() error = %q, want prefix 'invalid bearing JSON'", got)
	}
}

func TestParseRejectsTypeMismatch(t *testing.T) {
	_, err := ParseJSON([]byte(`{"ball_count": "nine"}`))
	if err == nil {
		t.Fatal("ParseJSON() error = nil, want non-nil for wrong field type")
	}
}

func TestParseRejectsUnknownField(t *testing.T) {
	_, err := ParseJSON([]byte(`{"shaft_speed_rpm": 1800, "ball_size": 5}`))
	if err == nil {
		t.Fatal("ParseJSON() error = nil, want non-nil for unknown field")
	}
	if got := err.Error(); !strings.Contains(got, "ball_size") {
		t.Errorf("ParseJSON() error = %q, want to mention unknown field", got)
	}
}

func TestParseRejectsTrailingData(t *testing.T) {
	_, err := ParseJSON([]byte(`{"ball_count": 9} {"ball_count": 8}`))
	if err == nil {
		t.Fatal("ParseJSON() error = nil, want non-nil for trailing JSON")
	}
}

func TestParseEmptyDocument(t *testing.T) {
	if _, err := ParseJSON([]byte(``)); err == nil {
		t.Fatal("ParseJSON() error = nil, want non-nil for empty document")
	}
}

func TestApplyDefaultsFillsNameAndRing(t *testing.T) {
	in, err := ParseJSON([]byte(`{"ball_count": 9, "shaft_speed_rpm": 1000}`))
	if err != nil {
		t.Fatalf("ParseJSON() error = %v, want nil", err)
	}
	ApplyDefaults(in)
	if in.Name != DefaultName {
		t.Errorf("Name = %q after defaults, want %q", in.Name, DefaultName)
	}
	if in.FixedRing != DefaultFixedRing {
		t.Errorf("FixedRing = %q after defaults, want %q", in.FixedRing, DefaultFixedRing)
	}
	if in.ContactAngleDeg != 0 {
		t.Errorf("ContactAngleDeg = %v after defaults, want 0", in.ContactAngleDeg)
	}
}

func TestLoadFileMissingReturnsError(t *testing.T) {
	_, err := LoadFile("/definitely/not/a/real/file.json")
	if err == nil {
		t.Fatal("LoadFile() error = nil, want non-nil for missing file")
	}
	if got := err.Error(); !strings.Contains(got, "cannot read bearing file") {
		t.Errorf("LoadFile() error = %q, want mention 'cannot read bearing file'", got)
	}
}
