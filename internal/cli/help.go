package cli

// usageText 是帮助文本，也是 help 子命令的输出。
//
// 文本里写明每条子命令的用法、JSON 输入字段、示例命令与失败行为，
// 供用户在没有文档的情况下自解释。
const usageText = `bpfo-kin —— rolling bearing defect characteristic frequency calculator

Reads shaft speed, rolling element count Z, pitch circle diameter Pd,
rolling element diameter Bd and contact angle beta from a JSON bearing
file, and prints the four characteristic defect frequencies under the
no-slip assumption:

  BPFO  outer race pass frequency   (Z/2)*fr*(1 - (Bd/Pd)*cos(beta))
  BPFI  inner race pass frequency   (Z/2)*fr*(1 + (Bd/Pd)*cos(beta))
  FTF   cage / fundamental train    (fr/2)*(1 - (Bd/Pd)*cos(beta))
  BSF   rolling element spin        fr*(Pd/(2*Bd))*(1 - ((Bd/Pd)*cos(beta))^2)

With the outer race fixed, BPFI is always larger than BPFO for a deep
groove bearing. The inner-race-fixed case swaps the signs of BPFO/BPFI.

Usage:
  bpfo-kin freqs <bearing.json>               print the four frequencies
  bpfo-kin check <bearing.json>               verify the cross rules
  bpfo-kin sweep <bearing.json> <end_deg> [steps]
                                             sweep contact angle 0..end_deg
  bpfo-kin rings <bearing.json>               outer vs inner race fixed
  bpfo-kin validate <bearing.json>            validate input, print geometry
  bpfo-kin model <name> [rpm]                 compute from a catalog model
  bpfo-kin models                             list catalog models
  bpfo-kin harmonics <bearing.json> [order]   print harmonic series
  bpfo-kin version                            print version
  bpfo-kin help                               print this help

The bearing file path may be "-" to read from stdin:
  cat example/6205.json | bpfo-kin freqs -

Input JSON fields (lengths in any consistent unit, speed in rpm, angle
in degrees):
  name, shaft_speed_rpm, ball_count, pitch_diameter, ball_diameter,
  contact_angle_deg, fixed_ring ("outer" or "inner", default "outer")

Example:
  bpfo-kin freqs example/6205.json

Failure behavior:
  zero or negative speed, ball_count < 3, ball_diameter >= pitch_diameter,
  contact angles that give |cos(beta)| > 1, malformed or unknown JSON
  fields, and missing files all print an error to stderr and exit with a
  non-zero code.
`

// printHelp 打印帮助文本到 stdout。
func (a *App) printHelp() {
	a.Fprint(usageText)
}
