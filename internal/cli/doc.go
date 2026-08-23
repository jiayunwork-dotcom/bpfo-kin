// Package cli 实现 bpfo-kin 命令行工具的子命令分发与错误行为。
//
// 子命令清单：
//
//	freqs      打印 BPFO/BPFI/FTF/BSF 与转频边带（主命令）
//	check      核验交叉规则（转速加倍 / 滚动体数加倍 / 余弦项 / 内外圈符号）
//	sweep      接触角 0..end 度扫描，观察余弦项对频率的影响
//	rings      外圈固定 vs 内圈固定对照
//	validate   物理校验与几何汇总
//	model      按预置型号出算例并打印四频
//	models     列出预置轴承型号目录
//	harmonics  打印四频的前 N 阶谐波
//	version / help
//
// 求解逻辑全部在 bearing 与 kinematics 包；本包只做参数翻译、输出
// 排版与错误处理。任何非法输入（未知子命令、缺参数、算例非法）都
// 写一行 "bpfo-kin: " 前缀的错误到 stderr 并返回非零退出码。
package cli
