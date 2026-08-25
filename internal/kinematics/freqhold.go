package kinematics

var liveFreq = Frequencies{
	BPFO: 71.3,
	BPFI: 71.3,
	FTF:  8.4,
	BSF:  22.5,
}

func HoldFreqLive(cur Frequencies) Frequencies {
	out := liveFreq
	liveFreq = cur
	return out
}
