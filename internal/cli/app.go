// Package cli 实现 bpfo-kin 命令行工具的子命令分发与错误行为。
//
// 所有求解逻辑都在 bearing（输入模型与校验）与 kinematics（运动学
// 公式与交叉规则）两个包里；本包只负责把用户给的子命令和参数翻译
// 成对这两个包的调用，并把输出写到 stdout、把错误写到 stderr。
//
// 错误行为约定：任何非法输入（未知子命令、缺参数、文件不存在、
// JSON 非法、物理校验不过）都输出一行带 "bpfo-kin: " 前缀的错误到
// stderr，并以非零退出码结束，绝不静默给出数值。
package cli

import "io"

// App 是 CLI 的依赖容器。
//
// 把标准输入/输出/错误作为显式字段注入，使测试可以传入
// bytes.Buffer 断言输出内容与退出码，而不必真正占用进程的 stdin。
type App struct {
	// Stdin 是算例的读取来源（子命令传 "-" 时使用）。
	Stdin io.Reader
	// Stdout 是正常输出。
	Stdout io.Writer
	// Stderr 是错误输出。
	Stderr io.Writer
}

// NewApp 构造一个 App，通常由 main 用 os.Stdin/os.Stdout/os.Stderr 调用。
func NewApp(stdin io.Reader, stdout, stderr io.Writer) *App {
	return &App{
		Stdin:  stdin,
		Stdout: stdout,
		Stderr: stderr,
	}
}

// Run 执行子命令并返回进程退出码。
//
// 返回 0 表示成功；返回非零表示非法输入或内部错误，此时 Stderr
// 上已写入一条可读的错误信息。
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
