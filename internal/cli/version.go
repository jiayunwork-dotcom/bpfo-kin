package cli

import "fmt"

// Version 是 CLI 版本号。
const Version = "1.0.0"

// printVersion 打印版本行到 stdout。
func (a *App) printVersion() {
	fmt.Fprintf(a.Stdout, "bpfo-kin %s\n", Version)
}

// CommandNames 返回全部子命令名，供帮助与错误提示复用。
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
