package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"bpfo-kin/internal/bearing"
)

var errInvalidSpeed = errors.New("shaft_speed_rpm must be > 0")

type sweepRequest struct {
	Input   bearing.Input `json:"input"`
	FromDeg float64       `json:"from_deg"`
	ToDeg   float64       `json:"to_deg"`
	Steps   int           `json:"steps"`
}

type harmonicsRequest struct {
	Input    bearing.Input `json:"input"`
	MaxOrder int           `json:"max_order"`
}

type spectrumRequest struct {
	Input    bearing.Input `json:"input"`
	MaxOrder int           `json:"max_order"`
}

type checksRequest struct {
	Input bearing.Input `json:"input"`
}

type modelsRequest struct {
	RPM float64 `json:"rpm"`
}

type sweepRow struct {
	AngleDeg     float64 `json:"angle_deg"`
	ContactRatio float64 `json:"contact_ratio"`
	BPFO         float64 `json:"bpfo"`
	BPFI         float64 `json:"bpfi"`
	FTF          float64 `json:"ftf"`
	BSF          float64 `json:"bsf"`
}

type harmonicRow struct {
	Label string  `json:"label"`
	Order int     `json:"order"`
	Hz    float64 `json:"hz"`
}

type spectrumLine struct {
	Label string  `json:"label"`
	Hz    float64 `json:"hz"`
}

type checkRow struct {
	Name   string `json:"name"`
	Pass   bool   `json:"pass"`
	Detail string `json:"detail"`
}

type modelRow struct {
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	BallCount     int     `json:"ball_count"`
	PitchDiameter float64 `json:"pitch_diameter"`
	BallDiameter  float64 `json:"ball_diameter"`
	ContactAngle  float64 `json:"contact_angle_deg"`
	BPFO          float64 `json:"bpfo"`
	BPFI          float64 `json:"bpfi"`
	FTF           float64 `json:"ftf"`
	BSF           float64 `json:"bsf"`
}

func decodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func inputFrom(r *http.Request) (*bearing.Input, error) {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var in bearing.Input
	if err := dec.Decode(&in); err != nil {
		return nil, err
	}
	bearing.ApplyDefaults(&in)
	if err := bearing.Validate(&in); err != nil {
		return nil, err
	}
	if err := bearing.ValidateFiniteInputs(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func boundSteps(v int, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
