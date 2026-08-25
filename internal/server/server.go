package server

import (
	"encoding/json"
	"net/http"

	"bpfo-kin/internal/bearing"
	"bpfo-kin/internal/kinematics"
)

func New() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/api/freqs", handleFreqs)
	mux.HandleFunc("/api/rings", handleRings)
	mux.HandleFunc("/api/sweep", handleSweep)
	mux.HandleFunc("/api/harmonics", handleHarmonics)
	mux.HandleFunc("/api/spectrum", handleSpectrum)
	mux.HandleFunc("/api/checks", handleChecks)
	mux.HandleFunc("/api/models", handleModels)
	return mux
}

func ListenAndServe(addr string) error {
	return http.ListenAndServe(addr, New())
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"service":   "bpfo-kin",
		"health":    "/health",
		"freqs":     "POST /api/freqs",
		"rings":     "POST /api/rings",
		"sweep":     "POST /api/sweep",
		"harmonics": "POST /api/harmonics",
		"spectrum":  "POST /api/spectrum",
		"checks":    "POST /api/checks",
		"models":    "POST /api/models",
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func handleFreqs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	in, err := readInput(r)
	if err != nil {
		writeError(w, err)
		return
	}
	f, err := kinematics.Compute(in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, map[string]float64{
		"bpfo":          f.BPFO,
		"bpfi":          f.BPFI,
		"ftf":           f.FTF,
		"bsf":           f.BSF,
		"shaft_hz":      f.ShaftHz,
		"sideband_low":  f.SidebandLow,
		"sideband_high": f.SidebandHigh,
	})
}

func handleRings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	in, err := readInput(r)
	if err != nil {
		writeError(w, err)
		return
	}
	comp, err := kinematics.CompareRings(in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, map[string]map[string]float64{
		"outer": {
			"bpfo": comp.Outer.BPFO,
			"bpfi": comp.Outer.BPFI,
			"ftf":  comp.Outer.FTF,
			"bsf":  comp.Outer.BSF,
		},
		"inner": {
			"bpfo": comp.Inner.BPFO,
			"bpfi": comp.Inner.BPFI,
			"ftf":  comp.Inner.FTF,
			"bsf":  comp.Inner.BSF,
		},
	})
}

func readInput(r *http.Request) (*bearing.Input, error) {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var in bearing.Input
	if err := dec.Decode(&in); err != nil {
		return nil, err
	}
	bearing.ApplyDefaults(&in)
	if err := bearing.Validate(&in); err != nil {
		return nil, bearing.BindBadInput(err)
	}
	if err := bearing.ValidateFiniteInputs(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}
