package bearing

// ApplyDefaults 填充未显式给出的可选字段：名称、固定环。
//
// ContactAngleDeg 缺省即 0 度，是深沟球轴承的默认接触角，无需改动；
// FixedRing 缺省为外圈固定（最常见的安装方式）。
func ApplyDefaults(in *Input) {
	if in.Name == "" {
		in.Name = DefaultName
	}
	if !in.HasFixedRing() {
		in.FixedRing = DefaultFixedRing
	}
}

// NormalizeRing 把固定环字符串规范化为 RingOuter / RingInner 之一。
//
// 空串视为外圈；其余非法值原样返回，由 Validate 负责报错。
func NormalizeRing(s string) string {
	switch s {
	case "", RingOuter:
		return RingOuter
	case RingInner:
		return RingInner
	default:
		return s
	}
}

// RingLabel 返回固定环的中文工程标签，供报表表头使用。
func RingLabel(ring string) string {
	if ring == RingInner {
		return "inner race fixed"
	}
	return "outer race fixed"
}
