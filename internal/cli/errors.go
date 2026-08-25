package cli

import "fmt"

const exitFailure = 1

func (a *App) fail(format string, v ...any) int {
	fmt.Fprintf(a.Stderr, "bpfo-kin: "+format+"\n", v...)
	return exitFailure
}

const exitSuccess = 0

func (a *App) Fprintf(format string, v ...any) {
	fmt.Fprintf(a.Stdout, format, v...)
}

func (a *App) Fprint(s string) {
	fmt.Fprint(a.Stdout, s)
}
