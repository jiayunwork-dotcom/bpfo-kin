package cli

import "io"

type App struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

func NewApp(stdin io.Reader, stdout, stderr io.Writer) *App {
	return &App{
		Stdin:  stdin,
		Stdout: stdout,
		Stderr: stderr,
	}
}

func (a *App) Run(args []string) int {
	if len(args) == 0 {
		return a.fail("missing subcommand; run 'bpfo-kin help'")
	}
	switch args[0] {
	case "freqs":
		if len(args) < 2 {
			return a.fail("freqs requires a bearing file argument (or '-' for stdin)")
		}
		return a.runFreqs(args[1])
	case "check":
		if len(args) < 2 {
			return a.fail("check requires a bearing file argument (or '-' for stdin)")
		}
		return a.runCheck(args[1])
	case "sweep":
		return a.runSweep(args[1:])
	case "rings":
		if len(args) < 2 {
			return a.fail("rings requires a bearing file argument (or '-' for stdin)")
		}
		return a.runRings(args[1])
	case "validate":
		if len(args) < 2 {
			return a.fail("validate requires a bearing file argument (or '-' for stdin)")
		}
		return a.runValidate(args[1])
	case "model":
		return a.runModel(args[1:])
	case "models":
		return a.runModels()
	case "harmonics":
		return a.runHarmonics(args[1:])
	case "version", "-v", "--version":
		a.printVersion()
		return 0
	case "help", "-h", "--help":
		a.printHelp()
		return 0
	default:
		return a.fail("unknown subcommand %q; run 'bpfo-kin help'", args[0])
	}
}
