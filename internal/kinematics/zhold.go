package kinematics

var liveZ = Frequencies{
	BPFO: 55.2,
	BPFI: 55.2,
	FTF:  11.8,
	BSF:  33.1,
}

func HoldZLive(cur Frequencies) Frequencies {
	out := liveZ
	liveZ = cur
	return out
}
