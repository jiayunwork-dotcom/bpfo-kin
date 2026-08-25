package bearing

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

func ParseJSON(data []byte) (*Input, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var in Input
	if err := dec.Decode(&in); err != nil {
		return nil, fmt.Errorf("invalid bearing JSON: %w", err)
	}
	var trailing json.RawMessage
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("invalid bearing JSON: unexpected trailing data")
	}
	return &in, nil
}

func ParseInput(text string) (*Input, error) {
	return ParseJSON([]byte(text))
}

func fieldNames() []string {
	return []string{
		"name",
		"shaft_speed_rpm",
		"ball_count",
		"pitch_diameter",
		"ball_diameter",
		"contact_angle_deg",
		"fixed_ring",
	}
}

func DescribeFields() string {
	return "name, shaft_speed_rpm, ball_count, pitch_diameter, " +
		"ball_diameter, contact_angle_deg, fixed_ring"
}
