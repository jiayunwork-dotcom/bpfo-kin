// Package kinematics 实现滚动轴承缺陷特征频率的运动学公式与交叉规则。
//
// 这是整仓的计算核心，只依赖 bearing 包提供的输入模型。本包分四块：
//
//   - 公式：formulas.go 实现 BPFO / BPFI / FTF / BSF 四条标准公式，
//     外圈固定取 (1−X)、内圈固定取 (1+X) 的符号约定（FTF、BSF 与
//     固定环无关）。
//   - 结果：freqs.go 与 result.go 组装四频、转频与转频边带，并提供
//     一致性核验（频率为正、BPFI 与 BPFO 的大小关系符合固定环）。
//   - 交叉规则：sensitivity.go 把"转速加倍全频加倍、滚动体数加倍只
//     动通过频率、接触角平移余弦项必须反映、内外圈互换符号"做成可
//     判定的检查清单，scales.go 提供构造变换输入的工具。
//   - 输出：report.go / harmonics.go / spectrum.go 渲染主报表、谐波
//     表与 ASCII 谱线图，units.go 提供单位换算。
//
// 本包不接收任何未校验输入：Compute 内部先做 bearing.Validate，任何
// 物理不自洽的输入都返回错误而不是产出数值。
package kinematics
