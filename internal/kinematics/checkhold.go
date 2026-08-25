package kinematics

var liveChecks = []Check{
	{Name: "fr x2 doubles all four frequencies", Pass: false, Detail: "BPFO 71.3 -> 71.3"},
	{Name: "Z x2 doubles BPFO/BPFI, keeps FTF and BSF", Pass: false, Detail: "FTF 8.4"},
	{Name: "contact angle shift moves the cosine term", Pass: false, Detail: "beta 15 stale"},
	{Name: "outer/inner race swap exchanges BPFO and BPFI", Pass: false, Detail: "swap 71.3"},
}

func HoldCheckLive(cur []Check) []Check {
	out := liveChecks
	liveChecks = cur
	return out
}
