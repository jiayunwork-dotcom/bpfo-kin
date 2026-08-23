package cli

import "fmt"

// exitFailure 是所有失败路径的退出码。
const exitFailure = 1

// fail 向 Stderr 写一行错误并以退出码 1 结束当前子命令。
//
// 消息统一带 "bpfo-kin: " 前缀，保证用户能区分工具自身的报错与
// 应用输出。
func (a *App) fail(format string, v ...any) int {
	fmt.Fprintf(a.Stderr, "bpfo-kin: "+format+"\n", v...)
	return exitFailure
}

// exitSuccess 是成功路径的退出码。
const exitSuccess = 0

// Fprintf 是向 Stdout 写格式化输出的便利方法。
func (a *App) Fprintf(format string, v ...any) {
	fmt.Fprintf(a.Stdout, format, v...)
}

// Fprint 是向 Stdout 写原始字符串的便利方法。
func (a *App) Fprint(s string) {
	fmt.Fprint(a.Stdout, s)
}
