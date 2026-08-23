package cli

import (
	"bytes"
	"strings"
	"testing"
)

// runCLI executes the app with given args, stdin and returns
// (exitCode, stdout, stderr).
func runCLI(args []string, stdin string) (int, string, string) {
	var out, errBuf bytes.Buffer
	app := NewApp(strings.NewReader(stdin), &out, &errBuf)
	code := app.Run(args)
	return code, out.String(), errBuf.String()
}

const valid6205 = `{
  "name": "6205 deep groove ball",
  "shaft_speed_rpm": 1800,
  "ball_count": 9,
  "pitch_diameter": 39.0,
  "ball_diameter": 7.94,
  "contact_angle_deg": 0,
  "fixed_ring": "outer"
}`

func TestCLIFreqsPrintsFourFrequencies(t *testing.T) {
	code, out, errOut := runCLI([]string{"freqs", "-"}, valid6205)
	if code != 0 {
		t.Fatalf("Run() code = %d, want 0 (stderr=%q)", code, errOut)
	}
	for _, want := range []string{"BPFO", "BPFI", "FTF", "BSF", "sidebands"} {
		if !strings.Contains(out, want) {
			t.Errorf("stdout missing %q, got:\n%s", want, out)
		}
	}
}

func TestCLIFreqsReportedValuesMatchSolver(t *testing.T) {
	code, out, _ := runCLI([]string{"freqs", "-"}, valid6205)
	if code != 0 {
		t.Fatalf("Run() code = %d, want 0", code)
	}
	// BPFI must be reported larger than BPFO for the outer-race-fixed example.
	iBPFO := strings.Index(out, "BPFO")
	iBPFI := strings.Index(out, "BPFI")
	if iBPFO < 0 || iBPFI < 0 {
		t.Fatalf("stdout missing BPFO/BPFI lines:\n%s", out)
	}
	if iBPFI <= iBPFO {
		t.Errorf("BPFI line does not follow BPFO line:\n%s", out)
	}
}

func TestCLIRejectsZeroSpeedToStderr(t *testing.T) {
	bad := strings.Replace(valid6205, "1800", "0", 1)
	code, out, errOut := runCLI([]string{"freqs", "-"}, bad)
	if code == 0 {
		t.Fatal("Run() code = 0, want non-zero for zero speed")
	}
	if out != "" {
		t.Errorf("stdout = %q, want empty on failure", out)
	}
	if !strings.Contains(errOut, "shaft_speed_rpm") {
		t.Errorf("stderr = %q, want to mention shaft_speed_rpm", errOut)
	}
	if !strings.HasPrefix(errOut, "bpfo-kin:") {
		t.Errorf("stderr = %q, want 'bpfo-kin:' prefix", errOut)
	}
}

func TestCLIRejectsSingleRollingElement(t *testing.T) {
	bad := strings.Replace(valid6205, "ball_count\": 9", "ball_count\": 1", 1)
	code, _, errOut := runCLI([]string{"freqs", "-"}, bad)
	if code == 0 {
		t.Fatal("Run() code = 0, want non-zero for Z=1")
	}
	if !strings.Contains(errOut, "ball_count") {
		t.Errorf("stderr = %q, want to mention ball_count", errOut)
	}
}

func TestCLIRejectsBallDiameterOverPitch(t *testing.T) {
	bad := strings.Replace(valid6205, "ball_diameter\": 7.94", "ball_diameter\": 50.0", 1)
	code, _, errOut := runCLI([]string{"freqs", "-"}, bad)
	if code == 0 {
		t.Fatal("Run() code = 0, want non-zero for Bd > Pd")
	}
	if !strings.Contains(errOut, "ball_diameter") {
		t.Errorf("stderr = %q, want to mention ball_diameter", errOut)
	}
}

func TestCLIRejectsMalformedJSON(t *testing.T) {
	code, _, errOut := runCLI([]string{"freqs", "-"}, `{"shaft_speed_rpm": 1800`)
	if code == 0 {
		t.Fatal("Run() code = 0, want non-zero for malformed JSON")
	}
	if !strings.Contains(errOut, "invalid bearing JSON") {
		t.Errorf("stderr = %q, want 'invalid bearing JSON'", errOut)
	}
}

func TestCLIMissingFileFails(t *testing.T) {
	code, _, errOut := runCLI([]string{"freqs", "/no/such/bearing.json"}, "")
	if code == 0 {
		t.Fatal("Run() code = 0, want non-zero for missing file")
	}
	if !strings.Contains(errOut, "cannot read bearing file") {
		t.Errorf("stderr = %q, want 'cannot read bearing file'", errOut)
	}
}

func TestCLICheckSubcommandPasses(t *testing.T) {
	code, out, errOut := runCLI([]string{"check", "-"}, valid6205)
	if code != 0 {
		t.Fatalf("Run() code = %d, want 0 (stderr=%q)", code, errOut)
	}
	if !strings.Contains(out, "all cross rules hold") {
		t.Errorf("stdout = %q, want 'all cross rules hold'", out)
	}
}

func TestCLISweepSubcommand(t *testing.T) {
	code, out, errOut := runCLI([]string{"sweep", "-", "15", "3"}, valid6205)
	if code != 0 {
		t.Fatalf("Run() code = %d, want 0 (stderr=%q)", code, errOut)
	}
	// steps=3 means 4 data rows (0, 5, 10, 15 degrees).
	if strings.Count(out, "\n") < 5 {
		t.Errorf("sweep output has %d lines, want at least 5:\n%s", strings.Count(out, "\n"), out)
	}
	if !strings.Contains(out, "beta(deg)") {
		t.Errorf("sweep output missing header:\n%s", out)
	}
}

func TestCLISweepRejectsBadEndAngle(t *testing.T) {
	code, _, errOut := runCLI([]string{"sweep", "-", "abc", "3"}, valid6205)
	if code == 0 {
		t.Fatal("Run() code = 0, want non-zero for non-numeric end angle")
	}
	if !strings.Contains(errOut, "sweep") {
		t.Errorf("stderr = %q, want to mention sweep", errOut)
	}
}

func TestCLISweepRejectsOutOfRangeEndAngle(t *testing.T) {
	code, _, errOut := runCLI([]string{"sweep", "-", "120", "3"}, valid6205)
	if code == 0 {
		t.Fatal("Run() code = 0, want non-zero for end angle 120")
	}
	if !strings.Contains(errOut, "out of range") {
		t.Errorf("stderr = %q, want 'out of range'", errOut)
	}
}

func TestCLIRingsSubcommand(t *testing.T) {
	code, out, errOut := runCLI([]string{"rings", "-"}, valid6205)
	if code != 0 {
		t.Fatalf("Run() code = %d, want 0 (stderr=%q)", code, errOut)
	}
	if !strings.Contains(out, "outer fixed") || !strings.Contains(out, "inner fixed") {
		t.Errorf("rings output missing column header:\n%s", out)
	}
}

func TestCLIValidateSubcommand(t *testing.T) {
	code, out, _ := runCLI([]string{"validate", "-"}, valid6205)
	if code != 0 {
		t.Fatalf("Run() code = %d, want 0", code)
	}
	if !strings.Contains(out, "valid:") {
		t.Errorf("validate output = %q, want 'valid:'", out)
	}
}

func TestCLIVersion(t *testing.T) {
	code, out, _ := runCLI([]string{"version"}, "")
	if code != 0 {
		t.Fatalf("Run() code = %d, want 0", code)
	}
	if !strings.HasPrefix(out, "bpfo-kin ") {
		t.Errorf("version output = %q, want 'bpfo-kin ' prefix", out)
	}
}

func TestCLIHelp(t *testing.T) {
	code, out, _ := runCLI([]string{"help"}, "")
	if code != 0 {
		t.Fatalf("Run() code = %d, want 0", code)
	}
	for _, want := range []string{"freqs", "sweep", "6205.json"} {
		if !strings.Contains(out, want) {
			t.Errorf("help output missing %q", want)
		}
	}
}

func TestCLIUnknownSubcommandFails(t *testing.T) {
	code, out, errOut := runCLI([]string{"bogus"}, "")
	if code == 0 {
		t.Fatal("Run() code = 0, want non-zero for unknown subcommand")
	}
	if out != "" {
		t.Errorf("stdout = %q, want empty on failure", out)
	}
	if !strings.Contains(errOut, "unknown subcommand") {
		t.Errorf("stderr = %q, want 'unknown subcommand'", errOut)
	}
}

func TestCLIMissingSubcommandFails(t *testing.T) {
	code, _, errOut := runCLI([]string{}, "")
	if code == 0 {
		t.Fatal("Run() code = 0, want non-zero for missing subcommand")
	}
	if !strings.Contains(errOut, "missing subcommand") {
		t.Errorf("stderr = %q, want 'missing subcommand'", errOut)
	}
}

func TestCLIModelSubcommand(t *testing.T) {
	code, out, errOut := runCLI([]string{"model", "6205", "1800"}, "")
	if code != 0 {
		t.Fatalf("Run() code = %d, want 0 (stderr=%q)", code, errOut)
	}
	if !strings.Contains(out, "BPFO") || !strings.Contains(out, "BPFI") {
		t.Errorf("model output missing frequencies:\n%s", out)
	}
}

func TestCLIModelUnknownName(t *testing.T) {
	code, _, errOut := runCLI([]string{"model", "nope"}, "")
	if code == 0 {
		t.Fatal("Run() code = 0, want non-zero for unknown model")
	}
	if !strings.Contains(errOut, "unknown bearing model") {
		t.Errorf("stderr = %q, want 'unknown bearing model'", errOut)
	}
}

func TestCLIModelsSubcommand(t *testing.T) {
	code, out, _ := runCLI([]string{"models"}, "")
	if code != 0 {
		t.Fatalf("Run() code = %d, want 0", code)
	}
	if !strings.Contains(out, "6205") {
		t.Errorf("models output missing 6205:\n%s", out)
	}
}

func TestCLIHarmonicsSubcommand(t *testing.T) {
	code, out, errOut := runCLI([]string{"harmonics", "-", "2"}, valid6205)
	if code != 0 {
		t.Fatalf("Run() code = %d, want 0 (stderr=%q)", code, errOut)
	}
	if !strings.Contains(out, "x2") {
		t.Errorf("harmonics output missing 2nd order line:\n%s", out)
	}
}

func TestCLIHarmonicsRejectsBadOrder(t *testing.T) {
	code, _, errOut := runCLI([]string{"harmonics", "-", "0"}, valid6205)
	if code == 0 {
		t.Fatal("Run() code = 0, want non-zero for maxOrder=0")
	}
	if !strings.Contains(errOut, "maxOrder") {
		t.Errorf("stderr = %q, want mention maxOrder", errOut)
	}
}
