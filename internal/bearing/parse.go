package bearing

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// ParseJSON 把一段 JSON 字节解析为 *Input。
//
// 它比裸 json.Unmarshal 更严格：未知字段直接报错（防止字段名拼错
// 后静默丢失参数），文档之后的尾随内容也报错。错误文案统一带
// "invalid bearing JSON" 前缀，CLI 用户看到即可判断是输入格式问题。
func ParseJSON(data []byte) (*Input, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var in Input
	if err := dec.Decode(&in); err != nil {
		return nil, fmt.Errorf("invalid bearing JSON: %w", err)
	}
	// 第二次 Decode 只为探测尾随内容：读到 io.EOF 才算文档结束。
	var trailing json.RawMessage
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("invalid bearing JSON: unexpected trailing data")
	}
	return &in, nil
}

// ParseInput 是 ParseJSON 的别名，接受字符串形式的 JSON。
func ParseInput(text string) (*Input, error) {
	return ParseJSON([]byte(text))
}

// fieldNames 返回 JSON 文件里可以填写的字段名清单，用于校验与提示。
func fieldNames() []string {
	return []string{
		"name",
		"shaft_speed_rpm",
		"ball_count",
		"pitch_diameter",
		"ball_diameter",
		"contact_angle_deg",
		"fixed_ring",
	}
}

// DescribeFields 生成一行字段说明，供 help 与错误提示复用。
func DescribeFields() string {
	return "name, shaft_speed_rpm, ball_count, pitch_diameter, " +
		"ball_diameter, contact_angle_deg, fixed_ring"
}
