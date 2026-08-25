package server

import (
	"net/http"

	"bpfo-kin/internal/bearing"
	"bpfo-kin/internal/kinematics"
)

func handleSweep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req sweepRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	bearing.ApplyDefaults(&req.Input)
	if err := bearing.ValidateGeometry(req.Input.BallCount, req.Input.PitchDiameter, req.Input.BallDiameter); err != nil {
		writeError(w, err)
		return
	}
	if req.Input.ShaftSpeedRPM <= 0 {
		writeError(w, errInvalidSpeed)
		return
	}
	from := req.FromDeg
	to := req.ToDeg
	if from == 0 && to == 0 {
		from = 0
		to = 90
	}
	steps := boundSteps(req.Steps, 2, 91)
	rows := make([]sweepRow, 0, steps)
	for i := 0; i < steps; i++ {
		deg := from + (to-from)*float64(i)/float64(steps-1)
		alt := kinematics.WithContactAngle(&req.Input, deg)
		f, err := kinematics.Compute(alt)
		if err != nil {
			writeError(w, err)
			return
		}
		rows = append(rows, sweepRow{
			AngleDeg:     deg,
			ContactRatio: alt.ContactRatio(),
			BPFO:         f.BPFO,
			BPFI:         f.BPFI,
			FTF:          f.FTF,
			BSF:          f.BSF,
		})
	}
	writeJSON(w, rows)
}

func handleHarmonics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req harmonicsRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	f, err := computeFrom(&req.Input)
	if err != nil {
		writeError(w, err)
		return
	}
	order := boundSteps(req.MaxOrder, 1, 40)
	rows := []harmonicRow{}
	for _, kv := range []struct {
		label string
		hz    float64
	}{
		{"BPFO", f.BPFO},
		{"BPFI", f.BPFI},
		{"FTF", f.FTF},
		{"BSF", f.BSF},
	} {
		for k := 1; k <= order; k++ {
			rows = append(rows, harmonicRow{Label: kv.label, Order: k, Hz: float64(k) * kv.hz})
		}
	}
	writeJSON(w, rows)
}

func handleSpectrum(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req spectrumRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	f, err := computeFrom(&req.Input)
	if err != nil {
		writeError(w, err)
		return
	}
	order := boundSteps(req.MaxOrder, 1, 40)
	comps := kinematics.BuildSpectrum(f, order)
	lines := make([]spectrumLine, 0, len(comps))
	for _, c := range comps {
		lines = append(lines, spectrumLine{Label: c.Label, Hz: c.Hz})
	}
	writeJSON(w, lines)
}

func handleChecks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req checksRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	bearing.ApplyDefaults(&req.Input)
	checks, err := kinematics.RunAllChecks(&req.Input)
	if err != nil {
		writeError(w, err)
		return
	}
	rows := make([]checkRow, 0, len(checks))
	for _, c := range checks {
		rows = append(rows, checkRow{Name: c.Name, Pass: c.Pass, Detail: c.Detail})
	}
	writeJSON(w, rows)
}

func handleModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req modelsRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	rpm := req.RPM
	if rpm <= 0 {
		rpm = 1800
	}
	rows := make([]modelRow, 0, len(bearing.Catalog))
	for _, m := range bearing.Catalog {
		f, err := kinematics.Compute(m.Input(rpm))
		if err != nil {
			writeError(w, err)
			return
		}
		rows = append(rows, modelRow{
			Name:          m.Name,
			Description:   m.Description,
			BallCount:     m.BallCount,
			PitchDiameter: m.PitchDiameter,
			BallDiameter:  m.BallDiameter,
			ContactAngle:  m.ContactAngleDeg,
			BPFO:          f.BPFO,
			BPFI:          f.BPFI,
			FTF:           f.FTF,
			BSF:           f.BSF,
		})
	}
	writeJSON(w, rows)
}

func computeFrom(in *bearing.Input) (*kinematics.Frequencies, error) {
	bearing.ApplyDefaults(in)
	if err := bearing.Validate(in); err != nil {
		return nil, err
	}
	if err := bearing.ValidateFiniteInputs(in); err != nil {
		return nil, err
	}
	return kinematics.Compute(in)
}
