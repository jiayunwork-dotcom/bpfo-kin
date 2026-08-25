package bearing

const (
	RingOuter = "outer"
	RingInner = "inner"
)

const (
	DefaultFixedRing       = RingOuter
	DefaultName            = "untitled bearing"
	DefaultContactAngleDeg = 0.0
	MinBallCount           = 3
	MaxContactAngleDeg     = 90.0
	MinContactAngleDeg     = 0.0
)

type Input struct {
	Name            string  `json:"name"`
	ShaftSpeedRPM   float64 `json:"shaft_speed_rpm"`
	BallCount       int     `json:"ball_count"`
	PitchDiameter   float64 `json:"pitch_diameter"`
	BallDiameter    float64 `json:"ball_diameter"`
	ContactAngleDeg float64 `json:"contact_angle_deg"`
	FixedRing       string  `json:"fixed_ring"`
}

func (in *Input) HasFixedRing() bool {
	return in.FixedRing != ""
}

func (in *Input) ContactRatio() float64 {
	return (in.BallDiameter / in.PitchDiameter) * CosDeg(in.ContactAngleDeg)
}

func (in *Input) DiameterRatio() float64 {
	return in.BallDiameter / in.PitchDiameter
}

func (in *Input) Clone() *Input {
	c := *in
	return &c
}

func (in *Input) Equal(o *Input) bool {
	if o == nil {
		return false
	}
	return in.Name == o.Name &&
		in.ShaftSpeedRPM == o.ShaftSpeedRPM &&
		in.BallCount == o.BallCount &&
		in.PitchDiameter == o.PitchDiameter &&
		in.BallDiameter == o.BallDiameter &&
		in.ContactAngleDeg == o.ContactAngleDeg &&
		in.FixedRing == o.FixedRing
}
