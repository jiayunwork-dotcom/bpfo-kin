// Command bpfo-kin 是滚动轴承缺陷特征频率核算命令行工具。
//
// 用户以 JSON 给出轴转速、滚动体数 Z、节圆直径 Pd、滚动体直径 Bd
// 与接触角 β，工具按无滑动运动学公式核算外圈通过频率 BPFO、内圈
// 通过频率 BPFI、保持架频率 FTF 与滚动体自旋频率 BSF，并给出转频
// 边带。所有求解逻辑位于 internal/ 包，main 只负责把参数转交给
// cli 包并透传退出码。
package main

import (
	"os"

	"bpfo-kin/internal/cli"
)

// main 把标准输入输出交给 cli.App，并以它的返回值为进程退出码。
//
// 非法输入（未知子命令、缺参数、算例不合法）都会由 cli 包写入
// stderr 并返回非零退出码，这里不做任何二次处理。
func main() {
	app := cli.NewApp(os.Stdin, os.Stdout, os.Stderr)
	os.Exit(app.Run(os.Args[1:]))
}
