package cli

import "fmt"

const Version = "1.0.0"

func (a *App) printVersion() {
	fmt.Fprintf(a.Stdout, "bpfo-kin %s\n", Version)
}

func CommandNames() []string {
	return []string{
		"freqs",
		"check",
		"sweep",
		"rings",
		"validate",
		"model",
		"models",
		"harmonics",
		"version",
		"help",
	}
}
